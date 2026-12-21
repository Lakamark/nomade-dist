package cli

import (
	"context"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

// preparePackage delegates preparation eligibility and
// reference creation to the package workflow.
func (cmd *packageCommand) preparePackage(ctx context.Context) int {
	if cmd.status != distribution.UpdateAvailable {
		_, err := cmd.builder.Prepare(
			ctx,
			cmd.snapshot,
			cmd.status,
			cmd.result.Target,
		)

		if err != nil {
			return cmd.reportPreparationFailure(err)
		}

		return exitSuccess
	}

	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Preparing local reference",
	)

	reference, err := cmd.builder.Prepare(
		ctx,
		cmd.snapshot,
		cmd.status,
		cmd.result.Target,
	)

	finish("Local reference prepared", err)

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

	if cmd.status != distribution.UpdateAvailable {
		writeDiagnosticf(cmd.stderr, "package %q: %v\n", cmd.name, err)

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
