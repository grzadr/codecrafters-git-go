package files

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
)

const (
	ChecksumByteSize = 20
	HashLength       = ChecksumByteSize * 2
)

// func calculateSHA1(data []byte) string {
// 	return fmt.Sprintf("%x",
// }

func verifyHash(hash string) error {
	if hashSize := len(hash); hashSize != HashLength {
		return fmt.Errorf(
			"expected hash %s of size %d, got %d",
			hash,
			HashLength,
			hashSize,
		)
	}
	return nil
}

type Checksum [ChecksumByteSize]byte

func NewChecksum(hash string) (Checksum, error) {
	if err := verifyHash(hash); err != nil {
		return Checksum{}, fmt.Errorf(
			"failed to init checksum %s: %w",
			hash,
			err,
		)
	}
	bytes, err := hex.DecodeString(hash)
	if err != nil {
		return Checksum{}, fmt.Errorf("failed to decode hash %s: %w", hash, err)
	}
	return Checksum(bytes), nil
}

func NewChecksumFromData(data []byte) Checksum {
	return Checksum(sha1.Sum(data))
}

func NewChecksumFromPath(path string) (Checksum, error) {
	data, err := readFileContent(path)
	if err != nil {
		return Checksum{}, fmt.Errorf("failed to read %s: %w", path, err)
	}

	return NewChecksumFromData(data), nil
}

func (s Checksum) String() string {
	return fmt.Sprintf("%x", s[:])
}

func (s Checksum) byteSize() int {
	return CheckSumByteSize
}

func (s Checksum) Paths() (string, string) {
	str := s.String()
	return str[:2], str[2:]
}
