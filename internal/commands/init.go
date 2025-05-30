package commands

import (
	"fmt"
	"log"
	"os"
)

func CmdInit(args []string) error {
	for _, dir := range []string{".git", ".git/objects", ".git/refs"} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("error creating directory: %w", err)
		}
	}

	headFileContents := []byte("ref: refs/heads/main\n")
	if err := os.WriteFile(".git/HEAD", headFileContents, 0o644); err != nil {
		return fmt.Errorf("error writing file: %w", err)
	}

	log.Println("Initialized git directory")
	return nil
}
