package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"log"
	"os"
	"path"
	"slices"
)

func compressData(data []byte) (encoded []byte, err error) {
	var b bytes.Buffer
	w := zlib.NewWriter(&b)

	if _, err = w.Write(data); err != nil {
		return nil, fmt.Errorf("failed to write to zlib writer: %w", err)
	}

	if err = w.Close(); err != nil {
		return nil, fmt.Errorf("failed to close zlib writer: %w", err)
	}

	return b.Bytes(), nil
}

func writeContent(hash Checksum, data []byte) error {
	major, minor := hash.Paths()
	dir := path.Join(ObjectsPath, major)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("error creating directory %s: %w", dir, err)
	}

	fullPath := path.Join(ObjectsPath, major, minor)
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return fmt.Errorf("failed to write %s content: %w", hash, err)
	}
	return nil
}

func WriteObject(filePath string) (sum Checksum, err error) {
	if len(filePath) == 0 {
		return sum, fmt.Errorf("filePath cannot be an empty string")
	}
	content, err := readFileContent(filePath)
	if err != nil {
		return sum, fmt.Errorf("failed to read %s content: %w", filePath, err)
	}

	header := []byte(fmt.Sprintf("blob %d\x00", len(content)))

	content = slices.Concat(header, content)

	compressed, err := compressData(content)
	if err != nil {
		return sum, fmt.Errorf("failed to compress %s file: %w", filePath, err)
	}
	sum = NewChecksumFromData(content)

	if err = writeContent(sum, compressed); err != nil {
		return sum, fmt.Errorf("failed to write %s content: %w", sum, err)
	}
	// fmt.Println(checksum)
	return sum, nil
}

func WriteTreeObject(root string) (hash Checksum, err error) {
	log.Println(root)
	// fsys := os.DirFS(root)

	rootTree := NewGitTree()

	paths, err := os.ReadDir(root)
	if err != nil {
		return hash, fmt.Errorf("failed to read root %s: %w", paths, err)
	}

	for _, d := range paths {
		header := EntryHeader{Name: d.Name()}
		var entryHash Checksum
		entryPath := path.Join(root, d.Name())
		if d.IsDir() {
			entryHash, err = WriteTreeObject(entryPath)
			header.Mode = ObjectModeDirectory
		} else {
			entryHash, err = WriteObject(entryPath)
			header.Mode = ObjectModeRegular
		}

		if err != nil {
			return hash, fmt.Errorf("failed to parse path %v: %w", d, err)
		}

		rootTree.Append(GitTreeEntry{Header: header, Hash: entryHash})
	}

	objTree := rootTree.AsObject()

	err = writeContent(objTree.Hash, objTree.Byte())

	return
}
