package main

import (
	"context"
	"io"
	"path/filepath"
	"time"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/workflow"
)

// packageCommand coordinates a single package operation.
//
// Each invocation owns its configuration, execution state
// and output streams. Git operations are delegated to the
// repository and package workflow.
type packageCommand struct {
	// Command configuration.
	name       string
	configPath string
	options    options

	// User interface.
	ui     display
	stdout io.Writer
	stderr io.Writer

	// Dependencies.
	repository *git.Repository
	builder    *workflow.PackageBuilder

	// Package execution state.
	snapshot git.Preparation
	status   distribution.Status
	expected string
	result   report

	// Execution timing.
	startedAt time.Time
}

// newPackageCommand initializes a command without loading
// configuration or executing Git operations.
func newPackageCommand(
	ui display,
	directory string,
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
	opts options,
) *packageCommand {
	repository := git.NewRepository(directory)

	return &packageCommand{
		name:       packageName,
		configPath: filepath.Join(directory, configurationFile),
		options:    opts,

		ui:     ui,
		stdout: stdout,
		stderr: stderr,

		repository: repository,
		builder:    workflow.NewPackageBuilder(repository),

		startedAt: time.Now(),
	}
}

// run executes the package workflow in the required order.
//
// Publication prerequisites are checked before remote inspection.
// Preparation and publication operate on the inspected snapshot.
func (cmd *packageCommand) run(ctx context.Context) int {
	if code, handled := reportContextError(ctx.Err(), cmd.stderr); handled {
		return code
	}

	if cmd.ui.rich {
		writeDiagnostic(cmd.stderr, "NomadeDist")
	}

	if code := cmd.loadPackage(ctx); code != exitSuccess {
		return code
	}

	if code := cmd.extractPackage(ctx); code != exitSuccess {
		return code
	}

	if cmd.options.publish {
		if code := cmd.checkPreparation(ctx); code != exitSuccess {
			return code
		}
	}

	if code := cmd.inspectPackage(ctx); code != exitSuccess {
		return code
	}

	if code := cmd.countCommits(ctx); code != exitSuccess {
		return code
	}

	if code, handled := reportContextError(ctx.Err(), cmd.stderr); handled {
		return code
	}

	if cmd.options.publish {
		if code := cmd.publishPackage(ctx); code != exitSuccess {
			return code
		}
	}

	if cmd.options.prepare {
		if code := cmd.preparePackage(ctx); code != exitSuccess {
			return code
		}
	}

	return cmd.renderPackage()
}

// loadPackage resolves the requested package and captures
// its configured source and distribution destination.
func (cmd *packageCommand) loadPackage(ctx context.Context) int {
	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Loading configuration",
	)

	configuration, err := config.Load(cmd.configPath)

	finish("Configuration loaded", err)

	if err != nil {
		writeDiagnostic(cmd.stderr, err)

		return exitFailure
	}

	finish = cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Resolving package",
	)

	pkg, err := configuration.Package(cmd.name)

	finish("Package resolved", err)

	if err != nil {
		writeDiagnosticf(cmd.stderr, "%s: %q\n", err, cmd.name)

		return exitFailure
	}

	cmd.snapshot = git.Preparation{
		Name:   cmd.name,
		Prefix: pkg.Prefix(),
		Remote: pkg.Remote(),
		Branch: pkg.Branch(),
	}

	cmd.result = report{
		Package: cmd.name,
		Source:  pkg.Prefix(),
		Remote:  remoteLabel(pkg.Remote()),
		Branch:  pkg.Branch(),
	}

	return exitSuccess
}

// extractPackage resolves the package history from HEAD
// and records whether the validated cache was reused.
func (cmd *packageCommand) extractPackage(ctx context.Context) int {
	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Extracting package",
	)

	commit, cached, err := cmd.builder.Extract(
		ctx,
		"HEAD",
		cmd.snapshot.Prefix,
	)

	message := "Package extracted"

	if cached {
		message = "Package extracted from cache"
	}

	finish(message, err)

	if err != nil {
		return cmd.reportInspectionFailure("extract", err)
	}

	cmd.snapshot.Commit = commit
	cmd.result.Local = commit
	cmd.result.Cached = cached

	return exitSuccess
}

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

// inspectPackage compares the extracted commit with the
// configured distribution and preserves the inspected target.
func (cmd *packageCommand) inspectPackage(ctx context.Context) int {
	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Inspecting distribution",
	)

	status, target, err := cmd.builder.Inspect(
		ctx,
		cmd.snapshot,
	)

	finish("Distribution inspected", err)

	if err != nil {
		return cmd.reportInspectionFailure("inspect", err)
	}

	cmd.status = status
	cmd.result.Target = target

	return exitSuccess
}

// countCommits computes ahead and behind counts only when
// the selected output format requires them.
func (cmd *packageCommand) countCommits(ctx context.Context) int {
	if !cmd.ui.rich && !cmd.options.json && !cmd.options.verbose {
		return exitSuccess
	}

	finish := cmd.ui.startStep(
		ctx,
		cmd.stderr,
		"Counting commits",
	)

	ahead, behind, err := cmd.repository.CountDifferences(
		ctx,
		cmd.snapshot.Commit,
		cmd.result.Target,
	)

	finish("Commits counted", err)

	if err != nil {
		return reportCountFailure(err, cmd.stderr)
	}

	cmd.result.Ahead = ahead
	cmd.result.Behind = behind

	return exitSuccess
}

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
	cmd.result.Ref = "refs/nomadrelay/prepared/" + cmd.name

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

// renderPackage writes the final package report and optional
// execution diagnostics.
func (cmd *packageCommand) renderPackage() int {
	if cmd.options.verbose {
		cmd.renderVerbose()
	}

	err := cmd.ui.render(
		cmd.stdout,
		cmd.options,
		cmd.result,
		cmd.status,
		time.Since(cmd.startedAt),
	)

	if err != nil {
		return cmd.reportRenderFailure(err)
	}

	return exitSuccess
}

// renderVerbose writes additional package comparison details.
func (cmd *packageCommand) renderVerbose() {
	writeDiagnosticf(
		cmd.stderr,
		"local=%s remote=%s cache_hit=%t ahead=%d behind=%d\n",
		cmd.result.Local,
		cmd.result.Target,
		cmd.result.Cached,
		cmd.result.Ahead,
		cmd.result.Behind,
	)
}

// reportInspectionFailure reports extraction or inspection
// failures without exposing raw Git diagnostics.
func (cmd *packageCommand) reportInspectionFailure(
	operation string,
	err error,
) int {
	if code, handled := reportContextError(err, cmd.stderr); handled {
		return code
	}

	writeDiagnosticf(
		cmd.stderr,
		"%s package %q: %s\n",
		operation,
		cmd.name,
		inspectionDiagnostic(err),
	)

	return exitFailure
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

// reportRenderFailure distinguishes output failures occurring
// before and after a verified publication.
func (cmd *packageCommand) reportRenderFailure(err error) int {
	if cmd.result.Pushed {
		writeDiagnosticf(
			cmd.stderr,
			"published and verified, but output failed: %v\n",
			err,
		)
	} else {
		writeDiagnosticf(cmd.stderr, "write status: %v\n", err)
	}

	return exitFailure
}
