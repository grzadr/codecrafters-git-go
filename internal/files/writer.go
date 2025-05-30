package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io/fs"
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

func writeContent(hash string, data []byte) error {
	dir := path.Join(ObjectsPath, hash[:2])
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("error creating directory %s: %w", dir, err)
	}

	fullPath := path.Join(ObjectsPath, hash[:2], hash[2:])
	if err := os.WriteFile(fullPath, data, 0o644); err != nil {
		return fmt.Errorf("failed to write %s content: %w", hash, err)
	}
	return nil
}

func WriteObject(filePath string) (err error) {
	if len(filePath) == 0 {
		return fmt.Errorf("filePath cannot be an empty string")
	}
	content, err := readFileContent(filePath)
	if err != nil {
		return fmt.Errorf("failed to read %s content: %w", filePath, err)
	}

	header := []byte(fmt.Sprintf("blob %d\x00", len(content)))

	content = slices.Concat(header, content)

	compressed, err := compressData(content)
	if err != nil {
		return fmt.Errorf("failed to compress %s file: %w", filePath, err)
	}
	checksum := calculateSHA1(content)

	if err = writeContent(checksum, compressed); err != nil {
		return fmt.Errorf("failed to write %s content: %w", checksum, err)
	}
	fmt.Println(checksum)
	return nil
}

func WriteTreeObjects(root string) (string, error) {
	log.Println(root)
	fsys := os.DirFS(root)

	tree_index := make(map[string]GitTree, 16)

	err := fs.WalkDir(
		fsys,
		".",
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			return nil
		},
	)
	if err != nil {
		return "", fmt.Errorf("error traversing %s: %w", root, err)
	}
	return "", nil
}
