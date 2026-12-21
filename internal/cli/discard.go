package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// runDiscard removes a local preparation without contacting
// the configured distribution repository.
func (ui display) runDiscard(
	ctx context.Context,
	directory string,
	name string,
	stdout io.Writer,
	stderr io.Writer,
	opts options,
) int {
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}

	if ui.rich {
		writeDiagnostic(stderr, "NomadeDist")
	}

	repository := git.NewRepository(directory)

	finish := ui.startStep(
		ctx,
		stderr,
		"Discarding local preparation",
	)

	commit, err := repository.DiscardPreparation(ctx, name)

	finish("Local preparation discarded", err)

	if err != nil {
		return reportDiscardFailure(err, stderr)
	}

	if opts.verbose {
		writeDiagnosticf(stderr, "discarded_commit=%s\n", commit)
	}

	err = ui.writeDiscardResult(
		stdout,
		name,
		commit,
		opts,
	)
	if err != nil {
		writeDiagnostic(
			stderr,
			"preparation discarded, but output failed",
		)

		return exitFailure
	}

	return exitSuccess
}

// reportDiscardFailure protects underlying Git diagnostics
// while preserving local preparation validation messages.
func reportDiscardFailure(err error, stderr io.Writer) int {
	if code, handled := reportContextError(err, stderr); handled {
		return code
	}

	var commandErr *git.CommandError
	var cleanupErr *git.CleanupError

	switch {
	case errors.As(err, &cleanupErr):
		writeDiagnostic(stderr, "discard: cleanup failed")

	case errors.As(err, &commandErr):
		writeDiagnostic(
			stderr,
			"discard: unable to access local preparation references",
		)

	default:
		writeDiagnosticf(stderr, "discard: %v\n", err)
	}

	return exitFailure
}

// writeDiscardResult renders a successful discard operation.
func (ui display) writeDiscardResult(
	stdout io.Writer,
	name string,
	commit string,
	opts options,
) error {
	if opts.json {
		result := map[string]string{
			"package":          name,
			"status":           "discarded",
			"discarded_commit": commit,
		}

		return json.NewEncoder(stdout).Encode(result)
	}

	if ui.rich {
		_, err := fmt.Fprintf(
			stdout,
			"\n  %s  %s  %.7s\n",
			name,
			ui.paint("✓ discarded", "32"),
			commit,
		)

		return err
	}

	_, err := fmt.Fprintf(stdout, "%s: discarded\n", name)

	return err
}
