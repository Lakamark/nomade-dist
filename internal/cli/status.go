package cli

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/git"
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

// reportCountFailure reports commit comparison failures without
// exposing raw Git output or repository information.
func reportCountFailure(err error, stderr io.Writer) int {
	if code, handled := reportContextError(err, stderr); handled {
		return code
	}

	writeDiagnostic(stderr, "unable to count commits")

	return exitFailure
}

// reportPublishFailure preserves publication recovery diagnostics
// while protecting underlying Git command and cleanup errors.
func reportPublishFailure(err error, stderr io.Writer) int {
	diagnostic := publishRecoveryDiagnostic(err)

	if diagnostic != nil {
		return reportPublishRecovery(err, diagnostic, stderr)
	}

	if code, handled := reportContextError(err, stderr); handled {
		return code
	}

	var cleanupErr *git.CleanupError
	var commandErr *git.CommandError

	switch {
	case errors.As(err, &cleanupErr):
		writeDiagnostic(
			stderr,
			"publish: temporary reference cleanup failed",
		)

	case errors.As(err, &commandErr):
		writeDiagnosticf(
			stderr,
			"publish: %s\n",
			inspectionDiagnostic(err),
		)

	default:
		writeDiagnosticf(stderr, "publish: %v\n", err)
	}

	return exitFailure
}

// reportPublishRecovery reports a publication failure that
// requires explicit recovery guidance.
//
// Cancellation and cleanup failures are reported independently
// from the publication outcome.
func reportPublishRecovery(
	err error,
	diagnostic error,
	stderr io.Writer,
) int {
	code := exitFailure

	switch {
	case hasContextError(err, context.Canceled):
		writeDiagnostic(stderr, "interrupted")
		code = exitInterrupted

	case hasContextError(err, context.DeadlineExceeded):
		writeDiagnostic(stderr, "deadline exceeded")
	}

	writeDiagnostic(stderr, diagnostic)

	var cleanupErr *git.CleanupError

	if errors.As(err, &cleanupErr) {
		writeDiagnostic(stderr, "temporary reference cleanup failed")
	}

	return code
}

// publishRecoveryDiagnostic selects the public diagnostic
// corresponding to a publication recovery condition.
func publishRecoveryDiagnostic(err error) error {
	switch {
	case errors.Is(err, git.ErrPublishUncertain):
		return git.ErrPublishUncertain

	case errors.Is(err, git.ErrPublishVerificationFailed):
		return git.ErrPublishVerificationFailed

	case errors.Is(err, git.ErrPublishCleanupFailed):
		return git.ErrPublishCleanupFailed

	default:
		return nil
	}
}

// recheckSource ensures that the approved package configuration
// and extracted revision still match the current repository.
//
// A user may change the configuration or source history while
// the publication confirmation prompt remains open.
func recheckSource(
	ctx context.Context,
	repository *git.Repository,
	path string,
	snapshot git.Preparation,
) error {
	configuration, err := config.Load(path)
	if err != nil {
		return errors.New(configurationDiagnostic(err))
	}

	pkg, err := configuration.Package(snapshot.Name)
	if err != nil {
		return err
	}

	if pkg.Remote() != snapshot.Remote ||
		pkg.Branch() != snapshot.Branch ||
		pkg.Prefix() != snapshot.Prefix {
		return fmt.Errorf("configuration changed during inspection")
	}

	commit, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		snapshot.Prefix,
	)
	if err != nil {
		return err
	}

	if commit != snapshot.Commit {
		return fmt.Errorf("source changed during inspection")
	}

	return nil
}
