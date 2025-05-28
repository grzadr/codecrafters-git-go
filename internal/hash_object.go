package internal

import (
	"bytes"
	"compress/zlib"
	"crypto/sha1"
	"flag"
	"fmt"
	"os"
	"path"
	"slices"
)

func calculateSHA1(data []byte) string {
	// h := sha1.New()
	// _, err := h.Write(data)
	// if err != nil {
	// 	return "", fmt.Errorf("failed to write to sha1: %w", err)
	// }
	// return string(h.Sum(nil)), nil

	return fmt.Sprintf("%x", sha1.Sum(data))
}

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

func writeObject(filePath string) (err error) {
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

func HashObject(args []string) error {
	hashObjectFlags := flag.NewFlagSet("hash-object", flag.ExitOnError)

	filePath := hashObjectFlags.String("w", "", "file path")

	if err := hashObjectFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse arguments: %w", err)
	}

	switch {
	case filePath != nil && len(*filePath) > 0:
		if err := writeObject(*filePath); err != nil {
			return fmt.Errorf("error hashing object %s: %w", *filePath, err)
		}

	default:
		return fmt.Errorf("no valid arguments specified command")
	}

	return nil
}
