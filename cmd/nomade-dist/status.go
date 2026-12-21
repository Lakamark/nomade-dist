package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/Lakamark/nomade-dist/internal/config"
	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

const configurationFile = "nomade-dist.json"

// runPackage inspects one immutable extraction for status or preparation.
func (ui display) runPackage(
	ctx context.Context,
	directory string,
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
	opts options,
) int {
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}

	start := time.Now()
	if ui.rich {
		fmt.Fprintln(stderr, "NomadeDist")
	}

	path := filepath.Join(directory, configurationFile)

	finish := ui.startStep(ctx, stderr, "Loading configuration")
	configuration, err := config.Load(path)
	finish("Configuration loaded", err)
	if err != nil {
		fmt.Fprintln(stderr, err)

		return exitFailure
	}

	finish = ui.startStep(ctx, stderr, "Resolving package")
	pkg, err := configuration.Package(packageName)
	finish("Package resolved", err)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %q\n", err, packageName)

		return exitFailure
	}

	repository := git.NewRepository(directory)

	finish = ui.startStep(ctx, stderr, "Extracting package")
	extractedCommit, cached, err := repository.ExtractSubtree(
		ctx,
		"HEAD",
		pkg.Prefix(),
	)
	message := "Package extracted"
	if cached {
		message = "Package extracted from cache"
	}
	finish(message, err)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}

		fmt.Fprintf(
			stderr,
			"extract package %q: %s\n",
			packageName,
			inspectionDiagnostic(err),
		)

		return exitFailure
	}

	snapshot := git.Preparation{
		Name:   packageName,
		Prefix: pkg.Prefix(),
		Remote: pkg.Remote(),
		Branch: pkg.Branch(),
		Commit: extractedCommit,
	}
	var expected string
	if opts.publish {
		finish = ui.startStep(ctx, stderr, "Checking preparation")
		expected, err = repository.PreparedTarget(ctx, snapshot)
		if err == nil {
			err = repository.CheckPublishDestination(ctx, pkg.Remote())
		}
		finish("Preparation checked", err)
		if err != nil {
			return reportPublishFailure(err, stderr)
		}
	}

	inspector := distribution.NewInspector(repository)

	finish = ui.startStep(ctx, stderr, "Inspecting distribution")
	status, target, err := inspector.InspectRemoteWithCommit(
		ctx,
		extractedCommit,
		pkg.Remote(),
		pkg.Branch(),
	)
	finish("Distribution inspected", err)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}

		fmt.Fprintf(
			stderr,
			"inspect package %q: %s\n",
			packageName,
			inspectionDiagnostic(err),
		)

		return exitFailure
	}

	result := report{
		Package: packageName,
		Source:  pkg.Prefix(),
		Remote:  remoteLabel(pkg.Remote()),
		Branch:  pkg.Branch(),
		Local:   extractedCommit,
		Target:  target,
		Cached:  cached,
	}

	if ui.rich || opts.json || opts.verbose {
		finish = ui.startStep(ctx, stderr, "Counting commits")

		result.Ahead, result.Behind, err = repository.CountDifferences(
			ctx,
			extractedCommit,
			target,
		)

		finish("Commits counted", err)

		if err != nil {
			return reportCountFailure(err, stderr)
		}
	}

	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}
	if opts.publish {
		if target != expected {
			return reportPublishFailure(fmt.Errorf("remote branch changed since preparation"), stderr)
		}
		if status != distribution.UpdateAvailable {
			return reportPublishFailure(fmt.Errorf("cannot publish: %s", status), stderr)
		}
		current, err := repository.PreparedTarget(ctx, snapshot)
		if err != nil {
			return reportPublishFailure(err, stderr)
		}
		if current != expected {
			return reportPublishFailure(fmt.Errorf("preparation changed during inspection"), stderr)
		}
		if opts.dryRun {
			result.DryRun = true
			result.Ref = "refs/nomadrelay/prepared/" + packageName
		} else {
			if !opts.yes {
				if err := confirmPush(ctx, stderr, snapshot, target); err != nil {
					return reportPublishFailure(err, stderr)
				}
			}
			// A user may leave the confirmation prompt open while editing
			// the configuration or committing a new source revision.
			if err := recheckSource(ctx, repository, path, snapshot); err != nil {
				return reportPublishFailure(err, stderr)
			}
			finish = ui.startStep(ctx, stderr, "Publishing and verifying")
			err := repository.PublishPrepared(ctx, snapshot, target)
			finish("Published and verified", err)
			if err != nil {
				return reportPublishFailure(err, stderr)
			}
			result.Pushed = true
			result.Target = extractedCommit
			result.Ahead, result.Behind = 0, 0
		}
	}
	if opts.prepare {
		create, err := status.ShouldPrepare()
		if err != nil {
			fmt.Fprintf(stderr, "package %q: %v\n", packageName, err)
			return exitFailure
		}
		if create {
			finish = ui.startStep(ctx, stderr, "Preparing local reference")
			result.Ref, err = repository.CreatePreparedRef(ctx, snapshot, target)
			finish("Local reference prepared", err)
			if err != nil {
				if code, handled := reportContextError(err, stderr); handled {
					return code
				}

				fmt.Fprintf(
					stderr,
					"prepare package %q: %s\n",
					packageName,
					preparationDiagnostic(packageName),
				)

				return exitFailure
			}
		}
	}
	if opts.verbose {
		fmt.Fprintf(stderr, "local=%s remote=%s cache_hit=%t ahead=%d behind=%d\n",
			extractedCommit, result.Target, cached, result.Ahead, result.Behind)
	}
	if err := ui.render(stdout, opts, result, status, time.Since(start)); err != nil {
		if result.Pushed {
			fmt.Fprintf(stderr, "published and verified, but output failed: %v\n", err)
		} else {
			fmt.Fprintf(stderr, "write status: %v\n", err)
		}
		return exitFailure
	}

	return exitSuccess
}

// reportCountFailure reports a safe diagnostic without exposing
// Git command output or sensitive repository information.
func reportCountFailure(err error, stderr io.Writer) int {
	if code, handled := reportContextError(err, stderr); handled {
		return code
	}

	fmt.Fprintln(stderr, "unable to count commits")

	return exitFailure
}

// reportPublishFailure preserves publication recovery diagnostics
// while protecting underlying Git command and cleanup errors.
func reportPublishFailure(err error, stderr io.Writer) int {
	if diagnostic := publishRecoveryDiagnostic(err); diagnostic != nil {
		code := exitFailure

		switch {
		case hasContextError(err, context.Canceled):
			fmt.Fprintln(stderr, "interrupted")
			code = exitInterrupted

		case hasContextError(err, context.DeadlineExceeded):
			fmt.Fprintln(stderr, "deadline exceeded")
		}

		fmt.Fprintln(stderr, diagnostic)

		var cleanupErr *git.CleanupError

		if errors.As(err, &cleanupErr) {
			fmt.Fprintln(
				stderr,
				"temporary reference cleanup failed",
			)
		}

		return code
	}

	if code, handled := reportContextError(err, stderr); handled {
		return code
	}

	var cleanupErr *git.CleanupError
	var commandErr *git.CommandError

	switch {
	case errors.As(err, &cleanupErr):
		fmt.Fprintln(
			stderr,
			"publish: temporary reference cleanup failed",
		)

	case errors.As(err, &commandErr):
		fmt.Fprintf(
			stderr,
			"publish: %s\n",
			inspectionDiagnostic(err),
		)

	default:
		fmt.Fprintf(stderr, "publish: %v\n", err)
	}

	return exitFailure
}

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

func recheckSource(ctx context.Context, repo *git.Repository, path string, p git.Preparation) error {
	cfg, err := config.Load(path)
	if err != nil {
		return err
	}
	pkg, err := cfg.Package(p.Name)
	if err != nil {
		return err
	}
	if pkg.Remote() != p.Remote || pkg.Branch() != p.Branch || pkg.Prefix() != p.Prefix {
		return fmt.Errorf("configuration changed during inspection")
	}
	id, err := repo.SplitSubtreeCached(ctx, "HEAD", p.Prefix)
	if err != nil {
		return err
	}
	if id != p.Commit {
		return fmt.Errorf("source changed during inspection")
	}
	return nil
}
