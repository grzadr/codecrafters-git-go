package commands

import (
	"flag"
	"fmt"
	"os"

	"github.com/codecrafters-io/git-starter-go/internal/files"
)

func CmdWriteTree(args []string) (err error) {
	writeTreeFlags := flag.NewFlagSet("write-tree", flag.ExitOnError)

	if err := writeTreeFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse arguments %v: %w", args, err)
	}

	var root string

	switch nArgs := writeTreeFlags.NArg(); nArgs{
	case 0:
		if root, err = os.Getwd(); err != nil {
			return fmt.Errorf("failed to get current workdir: %w", err)
		}
	case 1:
		root = writeTreeFlags.Arg(0)
	default:
		writeTreeFlags.Usage()
		return nil
	}

	hash, err := files.WriteTreeObjects(root)
	if err != nil {
		return fmt.Errorf("failed to write tree: %w", err)
	}

	fmt.Println(hash)

	return nil
}
