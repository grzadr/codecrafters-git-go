package files

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"io/fs"
	"iter"
	"strconv"
	"strings"
)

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

func (t GitObjectType) String() string {
	switch t {
	case GitObjectTypeBlob:
		return "blob"
	case GitObjectTypeTree:
		return "tree"
	default:
		return ""
	}
}

const GitObjectTypeStrSize = 4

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

func (o GitObject) ObjSize(sizeStr *string) (size int) {
	sizeStrLen := 0
	if sizeStr == nil {
		sizeStrLen = len(*sizeStr)
	} else {
		sizeStrLen = len(strconv.Itoa(o.Size))
	}
	return GitObjectTypeStrSize + 1 + sizeStrLen + 1 + len(o.Data)
}

func (o GitObject) Byte() (data []byte) {
	sizeStr := strconv.Itoa(o.Size)

	data = make([]byte, 0, o.ObjSize(&sizeStr))

	fmt.Appendf(data, "%s %s\x00", o.Type.String(), sizeStr)
	data = append(data, o.Data...)
	return
}

type GitBlobObject struct {
	GitObject
}

func NewGitBlobObjectFromData(data []byte) (obj GitBlobObject) {
	obj.Type = GitObjectTypeBlob
	obj.Hash = calculateSHA1(data)
	obj.Size = len(data)
	obj.Data = data

	return
}

func NewGitObjectFromPath(path string) (obj GitBlobObject, err error) {
	content, err := readFileContent(path)
	if err != nil {
		return GitBlobObject{}, err
	}

	obj = NewGitBlobObjectFromData(content)

	return
}

type GitTreeObject struct {
	GitObject
}

func NewGitTreeObject(hash string) (tree GitTreeObject, err error) {
	tree.GitObject, err = NewGitObject(hash)
	if err != nil {
		return
	}
	if tree.Type != GitObjectTypeTree {
		return tree, fmt.Errorf("error reading %s: not tree object", hash)
	}

	return
}

type ObjectMode int

const (
	ObjectModeInvalid      ObjectMode = -1
	ObjectModeRegular      ObjectMode = 100644
	ObjectModeExecutable   ObjectMode = 100755
	ObjectModeSymbolicLint ObjectMode = 120000
	ObjectModeDirectory    ObjectMode = 400000
)

func (m ObjectMode) toString() string {
	return strconv.Itoa(int(m))
}

func NewObjectMode(mode string) (ObjectMode, error) {
	m, err := strconv.Atoi(mode)
	if err != nil {
		return ObjectModeInvalid, fmt.Errorf(
			"failed to convert mode %s: %w",
			mode,
			err,
		)
	}
	switch obj := ObjectMode(m); obj {
	case ObjectModeRegular,
		ObjectModeExecutable,
		ObjectModeSymbolicLint,
		ObjectModeDirectory:
		return obj, nil
	default:
		return ObjectModeInvalid, fmt.Errorf("unknown object mode %s", mode)
	}
}

type GitTreeEntry struct {
	Mode     ObjectMode
	Name     string
	Checksum string
}

func NewTreeEntry(data []byte) (GitTreeEntry, error) {
	nameData, sumData, found := bytes.Cut(data, []byte{0x0})

	if !found {
		return GitTreeEntry{}, fmt.Errorf("tree entry missing 0x0 byte")
	}

	modeStr, name, found := strings.Cut(string(nameData), " ")

	if !found {
		return GitTreeEntry{}, fmt.Errorf("tree entry missing space separator")
	}

	mode, err := NewObjectMode(modeStr)
	if err != nil {
		return GitTreeEntry{}, fmt.Errorf(
			"failed to convert mode %s: %w",
			modeStr,
			err,
		)
	}

	sum := fmt.Sprintf("%x", sumData)

	return GitTreeEntry{Mode: mode, Name: name, Checksum: sum}, nil
}

func (g GitTreeEntry) Bytes() []byte {
	output := make([]byte, 0, 256)
	output = fmt.Appendf(output, "%s %s", g.Mode.toString(), g.Name)
	output = append(output, 0x0)

	bytes, err := hex.DecodeString(g.Checksum)
	if err != nil {
		panic(err)
	}

	output = append(output, bytes...)

	return output
}

func NewTreeEntryFromDirEntry(
	dir fs.DirEntry,
	sum string,
) (entry GitTreeEntry, err error) {
	entry.Name = dir.Name()

	if !dir.IsDir() {
		entry.Mode = ObjectModeRegular
		entry.Checksum = sum
	} else {
		entry.Mode = ObjectModeDirectory
	}
	return
}

type NextGitTreeEntry struct {
	Entry GitTreeEntry
	Err   error
}

const CheckSumByteSize = 20

func IterTreeObject(tree GitTreeObject) iter.Seq[NextGitTreeEntry] {
	return func(yield func(NextGitTreeEntry) bool) {
		data := tree.Data

		for len(data) > 0 {
			offset := bytes.Index(data, []byte{0x0}) + CheckSumByteSize + 1

			if offset > len(data) {
				yield(
					NextGitTreeEntry{Err: fmt.Errorf("unexpected end of data")},
				)
				return
			}

			entry, err := NewTreeEntry(data[:offset])
			if !yield(NextGitTreeEntry{Entry: entry, Err: err}) {
				return
			}
			data = data[offset:]
		}
	}
}

type GitTree []GitTreeEntry

func NewGitTree() GitTree {
	return make(GitTree, 0, 128)
}

func (t GitTree) AsBytes() (data []byte) {
	return
}
