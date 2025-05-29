package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"iter"
	"os"
	"path"
	"strconv"
	"strings"
)

const (
	ObjectsPath = ".git/objects"
)

func readFileContent(fullPath string) ([]byte, error) {
	if _, err := os.Stat(fullPath); err != nil {
		return nil, fmt.Errorf("file %s doesn't exist: %w", fullPath, err)
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", fullPath, err)
	}

	return data, nil
}

func decodeCompressedData(data []byte) (decoded []byte, err error) {
	b := bytes.NewBuffer(data)

	closer, err := zlib.NewReader(b)
	if err != nil {
		return nil, fmt.Errorf("failed to create zlib reader: %w", err)
	}
	defer func() {
		if errClose := closer.Close(); errClose != nil && err == nil {
			err = fmt.Errorf("failed to close zlib reader: %w", errClose)
		}
	}()

	decoded, err = io.ReadAll(closer)
	if err != nil {
		return nil, fmt.Errorf("failed to read zlib content: %w", err)
	}

	return decoded, nil
}

func readObject(hash string) (data []byte, err error) {
	if err := verifyHash(hash); err != nil {
		return nil, fmt.Errorf("hash %s verification failed: %w", hash, err)
	}
	fullPath := path.Join(ObjectsPath, hash[:2], hash[2:])

	content, err := readFileContent(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read object %s: %w", hash, err)
	}

	data, err = decodeCompressedData(content)
	if err != nil {
		return nil, fmt.Errorf("failed to decode data %s: %w", hash, err)
	}

	return data, nil
}

type GitObjectType int

const (
	GitObjectTypeUnknown GitObjectType = iota
	GitObjectTypeBlob
	GitObjectTypeTree
)

func NewGitObjectType(name string) GitObjectType {
	switch name {
	case "blob":
		return GitObjectTypeBlob
	case "tree":
		return GitObjectTypeTree
	default:
		return GitObjectTypeUnknown
	}
}

// func cutByByte(data []byte, sep byte) ([]byte, []byte, bool) {
// 	sepByte := slices.Index(data, sep)

// 	if sepByte == -1 {
// 		return data, nil, false
// 	}

// 	return data[:sepByte], data[sepByte+1:], true
// }

type GitObject struct {
	Hash string
	Type GitObjectType
	Size int
	Data []byte
}

func NewGitObject(hash string) (obj GitObject, err error) {
	obj.Hash = hash
	content, err := readObject(hash)
	if err != nil {
		return obj, fmt.Errorf("error reading object %s: %w", hash, err)
	}

	headerData, data, found := bytes.Cut(content, []byte{0x0})
	obj.Data = data

	if !found {
		return obj, fmt.Errorf(
			"error reading object %s: null byte not found",
			hash,
		)
	}

	objectTypeStr, sizeStr, found := strings.Cut(string(headerData), " ")
	if !found {
		return obj, fmt.Errorf(
			"error reading object %s: malformed header",
			hash,
		)
	}
	obj.Type = NewGitObjectType(objectTypeStr)
	if obj.Type == GitObjectTypeUnknown {
		return obj, fmt.Errorf(
			"error reading object %s: unknown object type %s",
			hash,
			objectTypeStr,
		)
	}

	if obj.Size, err = strconv.Atoi(sizeStr); err != nil {
		return obj, fmt.Errorf(
			"error reading object %s: failed to convert size %s",
			hash,
			sizeStr,
		)
	}

	return
}

type GitTreeObject struct {
	GitObject
}

func NewGitTreeObject(hash string) (obj GitTreeObject, err error) {
	obj.GitObject, err = NewGitObject(hash)
	if err != nil {
		return
	}
	if obj.Type != GitObjectTypeTree {
		return obj, fmt.Errorf("error reading %s: not tree object", hash)
	}

	return
}

type TreeEntry struct {
	Mode     int
	Name     string
	Checksum string
}

func NewTreeEntry(data []byte) (TreeEntry, error) {
	nameData, sumData, found := bytes.Cut(data, []byte{0x0})

	if !found {
		return TreeEntry{}, fmt.Errorf("tree entry missing 0x0 byte")
	}

	modeStr, name, found := strings.Cut(string(nameData), " ")

	if !found {
		return TreeEntry{}, fmt.Errorf("tree entry missing space separator")
	}

	mode, err := strconv.Atoi(modeStr)
	if err != nil {
		return TreeEntry{}, fmt.Errorf("failed to convert mode %s", modeStr)
	}

	sum := fmt.Sprintf("%x", sumData)
	// sum := string(sumData)
	// log.Printf("% X\n", sumData)

	return TreeEntry{Mode: mode, Name: name, Checksum: sum}, nil
}

type NextTreeEntry struct {
	Entry TreeEntry
	Err   error
}

const CheckSumByteSize = 20

func IterTreeObject(tree GitTreeObject) iter.Seq[NextTreeEntry] {
	return func(yield func(NextTreeEntry) bool) {
		data := tree.Data

		for len(data) > 0 {
			offset := bytes.Index(data, []byte{0x0}) + CheckSumByteSize + 1

			if offset > len(data) {
				yield(NextTreeEntry{Err: fmt.Errorf("unexpected end of data")})
				return
			}

			entry, err := NewTreeEntry(data[:offset])
			if !yield(NextTreeEntry{Entry: entry, Err: err}) {
				return
			}
			data = data[offset:]
		}
	}
}
