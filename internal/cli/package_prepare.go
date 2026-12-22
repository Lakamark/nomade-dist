package cli

import (
	"context"
	"errors"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// preparePackage delegates preparation eligibility and reference
// creation to the workflow.
//
// Progress is displayed only when an update is available.
func (cmd *packageCommand) preparePackage(ctx context.Context) int {
	var finish func(string, error)

	if cmd.status == distribution.UpdateAvailable {
		finish = cmd.ui.startStep(
			ctx,
			cmd.stderr,
			"Preparing local reference",
		)
	}

	reference, err := cmd.builder.Prepare(
		ctx,
		cmd.snapshot,
		cmd.status,
		cmd.result.Target,
	)

	if finish != nil {
		finish("Local reference prepared", err)
	}

	if err != nil {
		return cmd.reportPreparationFailure(err)
	}

	cmd.result.Ref = reference

	return exitSuccess
}

// reportPreparationFailure distinguishes distribution policy
// failures from Git reference creation failures.
func (cmd *packageCommand) reportPreparationFailure(err error) int {
	if code, handled := reportContextError(err, cmd.stderr); handled {

		return code
	}

	if errors.Is(err, git.ErrAlreadyPrepared) {
		writeDiagnostic(
			cmd.stderr,
			alreadyPreparedDiagnostic(cmd.name),
		)

		return exitFailure
	}

	if cmd.status != distribution.UpdateAvailable {
		writeDiagnosticf(
			cmd.stderr,
			"package %q: %v\n",
			cmd.name,
			err,
		)

		return exitFailure
	}

	writeDiagnosticf(
		cmd.stderr,
		"prepare package %q: %s\n",
		cmd.name,
		preparationDiagnostic(cmd.name),
	)

	return exitFailure
}
