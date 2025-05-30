package files

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"io"
	"os"
	"path"
)

const (
	ObjectsPath = ".git/objects"
)

func readFileContent(fullPath string) ([]byte, error) {
	if _, err := os.Stat(fullPath); err != nil {
		return nil, err
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", fullPath, err)
	}

	return data, nil
}

func calcCheckSum(path string) (string, error) {
	data, err := readFileContent(path)
	if err != nil {
		return "", fmt.Errorf("failed to read %s: %w", path, err)
	}

	return calculateSHA1(data), nil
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
