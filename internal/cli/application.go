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
  init <package> --dry-run Preview the first package distribution
  prepare <package>        Pin an eligible update locally
  publish <package>        Confirm and push, or use --dry-run to simulate
  review <package>         Create a branch for a pull request, or use --dry-run
  discard <package>        Remove a local preparation
  doctor                   Check the local environment
  --version                Show the current version

Use <command> --help for options.`

var commandSyntax = map[string]string{
	"list":    "list",
	"status":  "status (<package> | --all)",
	"init":    "init <package> --dry-run",
	"prepare": "prepare <package>",
	"publish": "publish <package> [--dry-run | --yes]",
	"review":  "review <package> [--dry-run | --yes]",
	"discard": "discard <package>",
	"doctor":  "doctor",
}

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

// run validates command-line arguments and dispatches execution
// to the appropriate command handler.
func run(
	ctx context.Context,
	directory string,
	args []string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if len(args) == 0 {
		writeDiagnostic(stderr, usageMessage)
		return exitInvalidUsage
	}

	command := args[0]

	if len(args) == 1 {
		switch command {
		case "--version":
			return printVersion(stdout, stderr)

		case "--help", "-h":
			fmt.Fprintln(stdout, helpMessage)
			return exitSuccess
		}
	}

	syntax, known := commandSyntax[command]
	if !known {
		switch command {
		case "--version", "--help", "-h":
			writeDiagnostic(stderr, usageMessage)

		default:
			writeDiagnostic(stderr, unknownCommandDiagnostic(command))
		}

		return exitInvalidUsage
	}

	if len(args) == 2 && (args[1] == "--help" || args[1] == "-h") {
		fmt.Fprintf(
			stdout,
			"Usage: nomade-dist %s [--plain | --json [--pretty]] [--no-color] [--verbose]\n",
			syntax,
		)

		return exitSuccess
	}

	name, opts, failure := parseCommand(command, args[1:])
	if failure != nil {
		writeDiagnostic(stderr, argumentDiagnostic(command, failure))
		return exitInvalidUsage
	}

	if name == "" && !opts.all && requiresPackageName(command) {
		writeDiagnostic(stderr, missingPackageDiagnostic(command))
		return exitInvalidUsage
	}

	ui := detectDisplay(stdout, stderr, opts)

	switch {
	case command == "init":
		if !opts.dryRun {
			writeDiagnostic(stderr, "Initialization currently requires --dry-run.")
			return exitInvalidUsage
		}

		cmd := newPackageCommand(
			ui,
			directory,
			name,
			stdout,
			stderr,
			opts,
		)

		return cmd.previewInitialization(ctx)
	case command == "discard":
		return ui.runDiscard(ctx, directory, name, stdout, stderr, opts)

	case command == "doctor":
		return ui.doctor(ctx, directory, stdout, stderr, opts)

	case command == "list" || opts.all:
		return ui.inventory(ctx, directory, stdout, stderr, opts)

	case (opts.publish || opts.review) && !opts.dryRun && !opts.yes && !canPrompt(stderr):
		writeDiagnostic(stderr, command+" requires an interactive terminal or --yes")
		return exitInvalidUsage

	default:
		return ui.runPackage(ctx, directory, name, stdout, stderr, opts)
	}
}

// requiresPackageName reports whether a known command requires
// a package name unless an alternative selector is provided.
func requiresPackageName(command string) bool {
	return command != "list" && command != "doctor"
}

// parseCommand validates command-specific flags and delegates
// shared argument parsing to parseArguments.
func parseCommand(command string, args []string) (string, options, *argumentError) {
	var flags options
	var rest []string

	for _, arg := range args {
		switch arg {
		case "--all":
			if command != "status" {
				return "", flags, &argumentError{
					kind:   unsupportedOption,
					option: arg,
				}
			}

			if flags.all {
				return "", flags, &argumentError{
					kind:   duplicateOption,
					option: arg,
				}
			}

			flags.all = true

		case "--yes":
			if command != "publish" && command != "review" {
				return "", flags, &argumentError{
					kind:   unsupportedOption,
					option: arg,
				}
			}

			if flags.yes {
				return "", flags, &argumentError{
					kind:   duplicateOption,
					option: arg,
				}
			}

			flags.yes = true

		default:
			rest = append(rest, arg)
		}
	}

	name, opts, failure := parseArguments(rest)
	if failure != nil {
		return "", opts, failure
	}

	opts.review = command == "review"
	opts.publish = command == "publish"
	opts.prepare = command == "prepare"
	opts.all = flags.all
	opts.yes = flags.yes

	if opts.dryRun && opts.yes {
		return "", opts, &argumentError{kind: conflictingPublishOptions}
	}

	if opts.dryRun && !opts.publish && !opts.review && command != "init" {
		return "", opts, &argumentError{
			kind:   unsupportedOption,
			option: "--dry-run",
		}
	}

	if name != "" && opts.all {
		return "", opts, &argumentError{kind: conflictingPackageSelection}
	}

	if name != "" && !requiresPackageName(command) {
		return "", opts, &argumentError{kind: invalidArguments}
	}

	return name, opts, nil
}
