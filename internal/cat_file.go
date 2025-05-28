package internal

import (
	"bytes"
	"compress/zlib"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"slices"
)

const (
	HashLength  = 40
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

func readObject(hash string) (err error) {
	fullPath := path.Join(ObjectsPath, hash[:2], hash[2:])

	data, err := readFileContent(fullPath)
	if err != nil {
		return fmt.Errorf("failed to read object %s: %w", hash, err)
	}

	decoded, err := decodeCompressedData(data)
	if err != nil {
		return fmt.Errorf("failed to decode data %s: %w", hash, err)
	}

	nullByte := slices.Index(decoded, 0x0)

	if nullByte == -1 {
		return fmt.Errorf(
			"object content malformed, failed to locate null byte",
		)
	}

	fmt.Print(string(decoded[nullByte+1:]))

	return nil
}

func CatFile(args []string) error {
	catFileFlags := flag.NewFlagSet("cat-file", flag.ExitOnError)

	objHash := catFileFlags.String("p", "", "object hash")

	if err := catFileFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse cat-file arguments: %w", err)
	}

	switch {
	case objHash != nil && len(*objHash) == HashLength:
		if err := readObject(*objHash); err != nil {
			return fmt.Errorf("error reading object: %w", err)
		}

	default:
		return fmt.Errorf("no valid arguments specified for cat-file command")
	}

	return nil
}
