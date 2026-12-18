package main

import (
	"fmt"
	"io"
	"os"
)

const (
	exitSuccess      = 0
	exitInvalidUsage = 2
	usageMessage     = "Usage: nomadrelay-dist <command> <package>"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usageMessage)

		return exitSuccess
	}

	fmt.Fprintln(stderr, usageMessage)

	return exitInvalidUsage
}
