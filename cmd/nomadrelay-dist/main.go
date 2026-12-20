package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
)

const (
	exitSuccess      = 0
	exitFailure      = 1
	exitInvalidUsage = 2
	exitInterrupted  = 130
	usageMessage     = "Usage: nomadrelay-dist <command> <package>"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)

	os.Exit(runWithSignals(
		ctx,
		stop,
		".",
		os.Args[1:],
		os.Stdout,
		os.Stderr,
	))
}

// runWithSignals executes the CLI and releases signal resources
// before returning the process exit code.
func runWithSignals(
	ctx context.Context,
	stop context.CancelFunc,
	directory string,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	defer stop()

	return run(ctx, directory, args, stdout, stderr)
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
