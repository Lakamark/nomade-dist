package cli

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
	usageMessage     = "Usage: nomade-dist <command> <package>"
)

const helpMessage = usageMessage + `

  list                     List packages and local preparations
  status <package> | --all Inspect one package or all packages
  prepare <package>        Pin an eligible update locally
  publish <package>        Confirm and push, or use --dry-run to simulate
  discard <package>        Remove a local preparation
  doctor                   Check the local environment
  --version                Show the current version

Use <command> --help for options.`

// Main executes the CLI and returns its exit code.
func Main() int {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
	)

	return runWithSignals(
		ctx,
		stop,
		".",
		os.Args[1:],
		os.Stdout,
		os.Stderr,
	)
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
	if len(args) == 1 && args[0] == "--version" {
		return printVersion(stdout, stderr)
	}

	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(stdout, helpMessage)

		return exitSuccess
	}

	if len(args) > 0 {
		command := args[0]
		if syntax, known := commandSyntax[command]; known {
			if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
				fmt.Fprintf(stdout, "Usage: nomade-dist %s [--plain | --json] [--no-color] [--verbose]\n", syntax)
				return exitSuccess
			}
			if name, opts, ok := parseCommand(command, args[1:]); ok {
				ui := detectDisplay(stdout, stderr, opts)
				switch {
				case command == "discard":
					return ui.runDiscard(ctx, directory, name, stdout, stderr, opts)
				case command == "doctor":
					return ui.doctor(ctx, directory, stdout, stderr, opts)
				case command == "list" || opts.all:
					return ui.inventory(ctx, directory, stdout, stderr, opts)
				case opts.publish && !opts.dryRun && !opts.yes && !canPrompt(stderr):
					writeDiagnostic(stderr, "publish requires an interactive terminal or --yes")
					return exitInvalidUsage
				default:
					return ui.runPackage(ctx, directory, name, stdout, stderr, opts)
				}
			}
		}
	}

	writeDiagnostic(stderr, usageMessage)

	return exitInvalidUsage
}

var commandSyntax = map[string]string{
	"list":    "list",
	"status":  "status (<package> | --all)",
	"prepare": "prepare <package>",
	"publish": "publish <package> [--dry-run | --yes]",
	"discard": "discard <package>",
	"doctor":  "doctor",
}

func parseCommand(command string, args []string) (string, options, bool) {
	var flags options
	var rest []string
	for _, arg := range args {
		switch arg {
		case "--all":
			if command != "status" || flags.all {
				return "", flags, false
			}
			flags.all = true
		case "--yes":
			if command != "publish" || flags.yes {
				return "", flags, false
			}
			flags.yes = true
		default:
			rest = append(rest, arg)
		}
	}
	needsName := !flags.all && command != "list" && command != "doctor"
	name, opts, ok := parseOptions(rest, needsName)
	opts.publish = command == "publish"
	opts.prepare = command == "prepare"
	opts.all, opts.yes = flags.all, flags.yes
	return name, opts, ok && (!opts.dryRun || (opts.publish && !opts.yes))
}
