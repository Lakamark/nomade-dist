package cli

import (
	"context"
	"io"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// loadPackage resolves the requested package and captures
// its configured source and distribution destination.
func (cmd *packageCommand) loadPackage(ctx context.Context) int {
	finish := cmd.startInspectionStep(ctx, "Loading configuration")

	configuration, err := config.Load(cmd.configPath)

	finish("Configuration loaded", err)

	if err != nil {
		writeDiagnostic(cmd.stderr, configurationDiagnostic(err))

		return exitFailure
	}

	finish = cmd.startInspectionStep(ctx, "Resolving package")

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
	finish := cmd.startInspectionStep(ctx, "Extracting package")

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

// inspectPackage compares the extracted commit with the
// configured distribution and preserves the inspected target.
func (cmd *packageCommand) inspectPackage(ctx context.Context) int {
	finish := cmd.startInspectionStep(ctx, "Inspecting distribution")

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

// countCommits computes divergence counters only when the
// selected output format requires them.
//
// Uninitialized distributions have no remote commit to compare.
// Skip the comparison and its progress indicator entirely.
func (cmd *packageCommand) countCommits(ctx context.Context) int {
	if cmd.status == distribution.NotInitialized {
		return exitSuccess
	}

	if !cmd.ui.rich && !cmd.options.json && !cmd.options.verbose {
		return exitSuccess
	}

	finish := cmd.startInspectionStep(ctx, "Counting commits")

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

// reportCountFailure reports commit comparison failures without
// exposing raw Git output or repository information.
func reportCountFailure(err error, stderr io.Writer) int {
	if code, handled := reportContextError(err, stderr); handled {
		return code
	}

	writeDiagnostic(stderr, "unable to count commits")

	return exitFailure
}

// startInspectionStep starts an interactive progress indicator.
// Successful status steps remain transient unless verbose output
// is requested. Other package commands retain their existing
// completion messages.
func (cmd *packageCommand) startInspectionStep(
	ctx context.Context,
	title string,
) func(string, error) {
	finish := cmd.ui.startStep(ctx, cmd.stderr, title)

	if cmd.options.usesDetailedProgress() {
		return finish
	}

	return func(_ string, err error) {
		finish("", err)
	}
}
