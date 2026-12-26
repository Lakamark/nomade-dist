package cli

import (
	"context"
	"fmt"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// previewInitialization validates and previews the first
// distribution of a package into an empty remote repository.
//
// The operation never creates remote references, pushes commits
// or modifies existing package preparations.
func (cmd *packageCommand) previewInitialization(
	ctx context.Context,
) int {
	if code, handled := reportContextError(ctx.Err(), cmd.stderr); handled {
		return code
	}

	if code := cmd.loadPackage(ctx); code != exitSuccess {
		return code
	}

	if err := cmd.repository.CheckPublishDestination(
		ctx,
		cmd.snapshot.Remote,
	); err != nil {
		if code, handled := reportContextError(err, cmd.stderr); handled {
			return code
		}

		writeDiagnostic(cmd.stderr, "invalid initialization destination")

		return exitFailure
	}

	if code := cmd.extractPackage(ctx); code != exitSuccess {
		return code
	}

	if code := cmd.inspectPackage(ctx); code != exitSuccess {
		return code
	}

	if cmd.status != distribution.NotInitialized {
		writeDiagnostic(
			cmd.stderr,
			"Initialization requires an empty remote repository.",
		)

		return exitFailure
	}

	if code, handled := reportContextError(ctx.Err(), cmd.stderr); handled {
		return code
	}

	return cmd.renderInitializationPreview()
}

// renderInitializationPreview describes the proposed initial
// distribution using the selected output format.
//
// JSON output takes precedence over interactive presentation.
// Redirected and plain output retain the compact text format.
func (cmd *packageCommand) renderInitializationPreview() int {
	var err error

	switch {
	case cmd.options.json:
		result := cmd.result
		result.Status = cmd.status.String()
		result.DryRun = true

		err = cmd.ui.renderJSON(
			cmd.stdout,
			result,
			cmd.options,
		)

	case cmd.ui.rich:
		err = cmd.renderRichInitializationPreview()

	default:
		_, err = fmt.Fprintf(
			cmd.stdout,
			"Dry run (no push): would initialize %s on %s at %.7s\n",
			printable(cmd.snapshot.Name),
			printable(cmd.snapshot.Branch),
			cmd.snapshot.Commit,
		)
	}

	if err != nil {
		writeDiagnostic(
			cmd.stderr,
			"unable to write initialization preview",
		)

		return exitFailure
	}

	return exitSuccess
}
