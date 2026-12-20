package main

import (
	"context"
	"fmt"
	"io"
	"os"
)

const (
	exitSuccess      = 0
	exitFailure      = 1
	exitInvalidUsage = 2
	exitInterrupted  = 130
	usageMessage     = "Usage: nomadrelay-dist <command> <package>"
)

func main() {
	os.Exit(run(
		context.Background(),
		".",
		os.Args[1:],
		os.Stdout,
		os.Stderr,
	))
}

func run(
	ctx context.Context,
	directory string,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, usageMessage)

		return exitSuccess
	}

	if len(args) == 2 && args[0] == "status" {
		return runStatus(ctx, directory, args[1], stdout, stderr)
	}

	fmt.Fprintln(stderr, usageMessage)

	return exitInvalidUsage
}
