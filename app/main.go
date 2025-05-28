package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/codecrafters-io/git-starter-go/internal"
)

// Usage: your_program.sh <command> <arg1> <arg2> ...
func main() {
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		log.Fatalln("usage: mygit <command> [<args>...]")
	}

	command := args[0]
	commandArgs := args[1:]

	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "usage: mygit <command> [<args>...]\n")
		os.Exit(1)
	}

	var err error

	switch command {
	case "init":
		err = internal.Init(commandArgs)
	case "cat-file":
		err = internal.CatFile(commandArgs)
	case "hash-object":
		err = internal.HashObject(commandArgs)
	default:
		log.Fatalf("unknown command: %s\n", command)
	}

	if err != nil {
		log.Fatalf("error during %s command execution: %s\n", command, err)
	}
}
