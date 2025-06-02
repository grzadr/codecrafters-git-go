package commands

import (
	"flag"
	"fmt"

	"github.com/codecrafters-io/git-starter-go/internal/files"
)

func lsTreeHash(hash string, nameOnly bool) (err error) {
	tree, err := files.NewGitTreeObject(hash)
	if err != nil {
		return fmt.Errorf("error reading tree %s: %w", hash, err)
	}

	for tree := range files.IterTreeObject(tree) {
		if nameOnly {
			fmt.Println(tree.Entry.Header.Name)
		} else {
			fmt.Printf(
				"%d %s %s\n",
				tree.Entry.Header.Mode,
				tree.Entry.Header.Name,
				tree.Entry.Hash,
			)
		}
	}

	return nil
}

func CmdLsTree(args []string) error {
	lsTreeFlags := flag.NewFlagSet("ls-tree", flag.ExitOnError)

	nameOnly := lsTreeFlags.Bool("name-only", false, "print only names")

	if err := lsTreeFlags.Parse(args); err != nil {
		return fmt.Errorf("failed to parse arguments %v: %w", args, err)
	}

	if lsTreeFlags.NArg() == 0 {
		lsTreeFlags.Usage()
		return nil
	}

	for _, arg := range lsTreeFlags.Args() {
		if err := lsTreeHash(arg, *nameOnly); err != nil {
			return fmt.Errorf("failed to ls tree object %s: %w", arg, err)
		}
	}

	return nil
}
