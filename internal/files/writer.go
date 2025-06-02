package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"log"
	"os"
	"path"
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

func WriteFile(path string) (Checksum, error) {
	blob, err := NewGitBlobObjectFromPath(path)
	if err != nil {
		return Checksum{}, err
	}
	err = blob.Save()
	return blob.Hash, err
}

func WriteTreeObject(root string) (hash Checksum, err error) {
	rootTree := NewGitTree()

	paths, err := os.ReadDir(root)
	if err != nil {
		return hash, fmt.Errorf("failed to read root %s: %w", paths, err)
	}

	for _, d := range paths {
		name := d.Name()
		if name == ".git" {
			continue
		}
		header := EntryHeader{Name: name}
		var entryHash Checksum
		entryPath := path.Join(root, name)
		if d.IsDir() {
			entryHash, err = WriteTreeObject(entryPath)
			header.Mode = ObjectModeDirectory
		} else {
			entryHash, err = WriteFile(entryPath)
			header.Mode = ObjectModeRegular
		}

		if err != nil {
			return hash, fmt.Errorf("failed to parse path %v: %w", d, err)
		}
		entry := GitTreeEntry{Header: header, Hash: entryHash}
		rootTree.Append(entry)
	}

	objTree := rootTree.AsObject()
	hash = objTree.Hash
	err = objTree.Save()

	return
}
