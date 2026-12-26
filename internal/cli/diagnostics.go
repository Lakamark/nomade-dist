package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/Lakamark/nomade-dist/internal/git"
)

const (
	fetchTimeoutMessage = "Fetching the remote branch timed out."
	fetchTimeoutAdvice  = "Check your network connection and try again."
)

// inspectionDiagnostic returns a safe user-facing diagnostic
// without exposing raw Git output or repository credentials.
func inspectionDiagnostic(err error) string {
	switch {
	case errors.Is(err, git.ErrShallowRepository):
		return git.ErrShallowRepository.Error()

	case errors.Is(err, git.ErrSubtreeCacheMismatch):
		return git.ErrSubtreeCacheMismatch.Error()

	case errors.Is(err, git.ErrUnsupportedRemoteProtocol):
		return git.ErrUnsupportedRemoteProtocol.Error()

	case errors.Is(err, git.ErrInvalidRemote):
		return git.ErrInvalidRemote.Error()

	case errors.Is(err, git.ErrInvalidBranch):
		return git.ErrInvalidBranch.Error()
	}

	diagnostics := additionalDiagnostics{}
	diagnostics.collect(err)

	if diagnostics.fetchTimeout {
		message := fetchTimeoutMessage + " " + fetchTimeoutAdvice

		if diagnostics.cleanup {
			message += " Temporary reference cleanup failed."
		}

		return message
	}

	if diagnostics.cleanup {
		return "inspection failed, temporary reference cleanup failed"
	}

	var commandErr *git.CommandError

	if errors.As(err, &commandErr) {
		switch commandErr.Command {
		case "fetch":
			return "unable to fetch the remote branch"

		case "rev-parse":
			return "unable to resolve a Git revision"

		case "merge-base":
			return "unable to compare Git histories"

		case "subtree":
			return "unable to extract the package history"
		}
	}

	return "unable to inspect the package"
}

// preparationDiagnostic returns the expected preparation references
// without exposing raw Git diagnostics or conflicting reference names.
func preparationDiagnostic(packageName string) string {
	return fmt.Sprintf(
		"unable to create preparation references %s and %s",
		git.PreparedNamespace+packageName,
		git.PreparationMetadataNamespace+packageName,
	)
}

// alreadyPreparedDiagnostic explains how to replace an
// existing local preparation explicitly.
func alreadyPreparedDiagnostic(packageName string) string {
	return fmt.Sprintf(
		"Package %q is already prepared.\n"+
			"Run nomade-dist discard %s before preparing it again.",
		packageName,
		packageName,
	)
}

// writeDiagnostic writes a best-effort diagnostic message.
//
// Diagnostic output failures must not override the original
// command failure or alter its exit code.
func writeDiagnostic(w io.Writer, args ...any) {
	_, _ = fmt.Fprintln(w, args...)
}

// writeDiagnosticf writes a formatted diagnostic message.
//
// Diagnostic output failures are intentionally ignored.
func writeDiagnosticf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

// configurationDiagnostic reports configuration failures
// without exposing private filesystem paths.
//
// JSON syntax errors retain their diagnostic details to help
// users correct malformed configuration documents.
func configurationDiagnostic(err error) string {
	var syntaxErr *json.SyntaxError

	if errors.As(err, &syntaxErr) {
		return fmt.Sprintf(
			"invalid configuration %s: %s",
			configurationFile,
			syntaxErr.Error(),
		)
	}

	return fmt.Sprintf(
		"unable to load %s",
		configurationFile,
	)
}

// isDisplayableCommand reports whether an unknown command resembles
// a short CLI command suitable for inclusion in diagnostics.
func isDisplayableCommand(command string) bool {
	if len(command) == 0 || len(command) > 32 {
		return false
	}

	for i := 0; i < len(command); i++ {
		c := command[i]

		if c >= 'a' && c <= 'z' {
			continue
		}

		if c == '-' && i > 0 && i < len(command)-1 {
			continue
		}

		return false
	}

	return true
}

// unknownCommandDiagnostic returns an actionable diagnostic
// while restricting which command names may be displayed.
func unknownCommandDiagnostic(command string) string {
	if !isDisplayableCommand(command) {
		return "Unknown command. Run nomade-dist --help."
	}

	return fmt.Sprintf(
		"Unknown command %q. Run nomade-dist --help.",
		command,
	)
}

// missingPackageDiagnostic returns the package selection
// diagnostic for a known command.
func missingPackageDiagnostic(command string) string {
	return fmt.Sprintf(
		"Missing package name. Run nomade-dist %s --help.",
		command,
	)
}

// unknownOptionDiagnostic restricts the display of unknown options
// to short, recognizable long-option names.
func unknownOptionDiagnostic(command, option string) string {
	name, found := strings.CutPrefix(option, "--")

	if !found || !isDisplayableCommand(name) {
		return fmt.Sprintf(
			"Unknown option. Run nomade-dist %s --help.",
			command,
		)
	}

	return fmt.Sprintf(
		"Unknown option %q. Run nomade-dist %s --help.",
		option,
		command,
	)
}

// argumentDiagnostic translates argument validation failures
// into user-facing diagnostics.
func argumentDiagnostic(command string, failure *argumentError) string {
	switch failure.kind {
	case unknownOption:
		return unknownOptionDiagnostic(command, failure.option)

	case prettyRequiresJSON:
		return "Option --pretty requires --json."

	case conflictingOutputFormats:
		return "Options --json and --plain cannot be used together."

	case conflictingPublishOptions:
		return "Options --dry-run and --yes cannot be used together."

	case conflictingPackageSelection:
		return "A package name cannot be combined with --all."

	case duplicateOption:
		return fmt.Sprintf(
			"Option %q was specified more than once.",
			failure.option,
		)

	case unsupportedOption:
		return fmt.Sprintf(
			"Option %q is not supported by %s.",
			failure.option,
			command,
		)

	default:
		return usageMessage
	}
}
