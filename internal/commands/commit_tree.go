package commands

import (
	"flag"
	"fmt"

	"github.com/codecrafters-io/git-starter-go/internal/files"
)

func CmdCommitTree(args []string) error {
	commitTreeFlags := flag.NewFlagSet("commit-tree", flag.ExitOnError)

	parent := commitTreeFlags.String("p", "", "parent commit")
	message := commitTreeFlags.String("m", "", "commit message")
	tree := args[0]
	args = args[1:]

	if err := commitTreeFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse commit-tree arguments: %w", err)
	}

	if commitTreeFlags.NArg() != 0 || len(*message) == 0 {
		commitTreeFlags.Usage()
		return nil
	}

	hash, err := files.WriteCommit(tree, parent, *message)
	if err != nil {
		return err
	}

	fmt.Println(hash)

	return nil
}
