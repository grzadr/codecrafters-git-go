package files

import (
	"crypto/sha1"
	"fmt"
)

const HashLength = 40

func calculateSHA1(data []byte) string {
	return fmt.Sprintf("%x", sha1.Sum(data))
}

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


