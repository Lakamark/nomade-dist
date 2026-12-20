package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

const configurationFile = "nomadrelay-dist.json"

// runStatus executes the distribution status command.
func runStatus(
	ctx context.Context,
	directory string,
	packageName string,
	stdout io.Writer,
	stderr io.Writer,
) int {
	if code, handled := reportContextError(ctx.Err(), stderr); handled {
		return code
	}

	path := filepath.Join(directory, configurationFile)

	configuration, err := config.Load(path)
	if err != nil {
		fmt.Fprintln(stderr, err)

		return exitFailure
	}

	pkg, err := configuration.Package(packageName)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %q\n", err, packageName)

		return exitFailure
	}

	repository := git.NewRepository(directory)

	extractedCommit, err := repository.SplitSubtreeCached(
		ctx,
		"HEAD",
		pkg.Prefix(),
	)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}

		fmt.Fprintf(
			stderr,
			"extract package %q: %v\n",
			packageName,
			err,
		)

		return exitFailure
	}

	inspector := distribution.NewInspector(repository)

	status, err := inspector.InspectRemote(
		ctx,
		extractedCommit,
		pkg.Remote(),
		pkg.Branch(),
	)
	if err != nil {
		if code, handled := reportContextError(err, stderr); handled {
			return code
		}

		fmt.Fprintf(
			stderr,
			"inspect package %q: %v\n",
			packageName,
			err,
		)

		return exitFailure
	}

	fmt.Fprintf(stdout, "%s: %s\n", packageName, status)

	return exitSuccess
}

// reportContextError reports cancellation and deadline errors
// while preserving additional joined errors.
func reportContextError(err error, stderr io.Writer) (int, bool) {
	switch {
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(stderr, "interrupted")
		reportAdditionalErrors(err, stderr)

		return exitInterrupted, true

	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintln(stderr, "deadline exceeded")
		reportAdditionalErrors(err, stderr)

		return exitFailure, true

	default:
		return 0, false
	}
}

// reportAdditionalErrors reports non-context errors from
// joined or wrapped context errors.
func reportAdditionalErrors(err error, stderr io.Writer) {
	if err == nil {
		return
	}

	if !errors.Is(err, context.Canceled) &&
		!errors.Is(err, context.DeadlineExceeded) {
		fmt.Fprintln(stderr, err)

		return
	}

	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, child := range joined.Unwrap() {
			reportAdditionalErrors(child, stderr)
		}

		return
	}

	reportAdditionalErrors(errors.Unwrap(err), stderr)
}

func TestReportContextErrorPreservesWrappedJoinedErrors(t *testing.T) {
	t.Parallel()

	cleanupErr := errors.New("unable to remove temporary reference")

	err := fmt.Errorf(
		"inspect distribution: %w",
		errors.Join(
			fmt.Errorf("git fetch: %w", context.Canceled),
			fmt.Errorf("cleanup: %w", cleanupErr),
		),
	)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != 130 {
		t.Fatalf("expected exit code 130, got %d", code)
	}

	const expected = "interrupted\ncleanup: unable to remove temporary reference\n"

	if stderr.String() != expected {
		t.Fatalf("expected stderr %q, got %q", expected, stderr.String())
	}
}

func TestReportContextErrorPreservesDeadlineCleanupError(t *testing.T) {
	t.Parallel()

	cleanupErr := errors.New("unable to remove temporary reference")

	err := errors.Join(
		fmt.Errorf("git fetch: %w", context.DeadlineExceeded),
		fmt.Errorf("cleanup: %w", cleanupErr),
	)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != 1 {
		t.Fatalf("expected exit code 1, got %d", code)
	}

	const expected = "deadline exceeded\ncleanup: unable to remove temporary reference\n"

	if stderr.String() != expected {
		t.Fatalf("expected stderr %q, got %q", expected, stderr.String())
	}
}
