package commands

import (
	"flag"
	"fmt"

	"github.com/codecrafters-io/git-starter-go/internal/files"
)

func catFileHash(hash string) error {
	object, err := files.NewGitObject(hash)
	if err != nil {
		return fmt.Errorf("error reading %s: %w", hash, err)
	}

	fmt.Print(string(object.Data))

	return nil
}

func CmdCatFile(args []string) error {
	catFileFlags := flag.NewFlagSet("cat-file", flag.ExitOnError)

	objHash := catFileFlags.String("p", "", "object hash")

	if err := catFileFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse cat-file arguments: %w", err)
	}

	switch {
	case objHash != nil:
		if err := catFileHash(*objHash); err != nil {
			return fmt.Errorf("error reading object: %w", err)
		}

	default:
		return fmt.Errorf("no valid arguments specified for cat-file command")
	}

	return nil
}
