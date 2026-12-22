package cli

import (
	"context"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// checkPreparation validates the local preparation and
// publication destination before any remote inspection.
func (cmd *packageCommand) checkPreparation(ctx context.Context) int {
	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Checking preparation",
	)

	expected, err := cmd.repository.PreparedTarget(
		ctx,
		cmd.snapshot,
	)

	if err == nil {
		err = cmd.repository.CheckPublishDestination(
			ctx,
			cmd.snapshot.Remote,
		)
	}

	finish("Preparation checked", err)

	if err != nil {
		return reportPublishFailure(err, cmd.stderr)
	}

	cmd.expected = expected

	return exitSuccess
}

// publishPackage validates the inspected snapshot before
// requesting consent or executing a publication.
func (cmd *packageCommand) publishPackage(ctx context.Context) int {
	err := cmd.builder.ValidatePublication(
		ctx,
		cmd.snapshot,
		cmd.status,
		cmd.result.Target,
		cmd.expected,
	)
	if err != nil {
		return reportPublishFailure(err, cmd.stderr)
	}

	if cmd.options.dryRun {
		return cmd.simulatePublication()
	}

	if code := cmd.confirmPublication(ctx); code != exitSuccess {
		return code
	}

	return cmd.executePublication(ctx)
}

// simulatePublication prepares the output of a dry run
// without modifying local or remote references.
func (cmd *packageCommand) simulatePublication() int {
	cmd.result.DryRun = true
	cmd.result.Ref = git.PreparedNamespace + cmd.name

	return exitSuccess
}

// confirmPublication obtains explicit user consent unless
// confirmation was already supplied through command options.
func (cmd *packageCommand) confirmPublication(ctx context.Context) int {
	if cmd.options.yes {
		return exitSuccess
	}

	err := confirmPush(
		ctx,
		cmd.stderr,
		cmd.snapshot,
		cmd.result.Target,
	)
	if err != nil {
		return reportPublishFailure(err, cmd.stderr)
	}

	return exitSuccess
}

// executePublication rechecks the source after confirmation
// and publishes the approved package exactly once.
func (cmd *packageCommand) executePublication(ctx context.Context) int {
	err := recheckSource(
		ctx,
		cmd.repository,
		cmd.configPath,
		cmd.snapshot,
	)
	if err != nil {
		return reportPublishFailure(err, cmd.stderr)
	}

	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Publishing and verifying",
	)

	err = cmd.builder.Publish(
		ctx,
		cmd.snapshot,
		cmd.status,
		cmd.result.Target,
		cmd.expected,
	)

	finish("Published and verified", err)

	if err != nil {
		return reportPublishFailure(err, cmd.stderr)
	}

	cmd.result.Pushed = true
	cmd.result.Target = cmd.snapshot.Commit
	cmd.result.Ahead = 0
	cmd.result.Behind = 0

	return exitSuccess
}
