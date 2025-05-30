package commands

import (
	"flag"
	"fmt"
)

func CmdWriteTree(args []string) error {
	writeTreeFlags := flag.NewFlagSet("write-tree", flag.ExitOnError)

	if err := writeTreeFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse arguments %v: %w", args, err)
	}

	if writeTreeFlags.NArg() != 0 {
		writeTreeFlags.Usage()
		return nil
	}

	return nil
}
