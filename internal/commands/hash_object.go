package commands

import (
	"flag"
	"fmt"

	"github.com/codecrafters-io/git-starter-go/internal/files"
)

func CmdHashObject(args []string) error {
	hashObjectFlags := flag.NewFlagSet("hash-object", flag.ExitOnError)

	filePath := hashObjectFlags.String("w", "", "file path")

	if err := hashObjectFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse arguments: %w", err)
	}

	switch {
	case filePath != nil:
		sum, err := files.WriteObject(*filePath)
		if err != nil {
			return fmt.Errorf("error hashing object %s: %w", *filePath, err)
		}
		fmt.Println(sum)

	default:
		return fmt.Errorf("no valid arguments specified command")
	}

	return nil
}
