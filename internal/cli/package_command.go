package cli

import (
	"context"
	"io"
	"path/filepath"
	"time"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/workflow"
)

const configurationFile = "nomade-dist.json"

// runPackage initializes and executes a single package command.
//
// The command owns its execution state and delegates package
// operations to the workflow layer.
func (ui display) runPackage(
	ctx context.Context,
	directory string,
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
	opts options,
) int {
	cmd := newPackageCommand(
		ui,
		directory,
		packageName,
		stdout,
		stderr,
		opts,
	)

	return cmd.run(ctx)
}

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

	if cmd.ui.rich && cmd.options.usesDetailedProgress() {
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

	if cmd.options.review {
		return cmd.reviewPackage(ctx)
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
