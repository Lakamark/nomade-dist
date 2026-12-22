package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestRunStatusRejectsCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	directory := t.TempDir()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run(
		ctx,
		directory,
		[]string{"status", "core"},
		&stdout,
		&stderr,
	)

	if exitCode != exitInterrupted {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitInterrupted,
			exitCode,
		)
	}

	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}

	if !strings.Contains(stderr.String(), "interrupted") {
		t.Fatalf("expected interruption message, got %q", stderr.String())
	}
}

func TestRunStatusRejectsExpiredDeadline(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithDeadline(
		context.Background(),
		time.Now().Add(-time.Second),
	)
	defer cancel()

	directory := t.TempDir()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := run(
		ctx,
		directory,
		[]string{"status", "core"},
		&stdout,
		&stderr,
	)

	if exitCode != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			exitCode,
		)
	}

	if stdout.Len() != 0 {
		t.Fatalf("expected empty stdout, got %q", stdout.String())
	}

	if !strings.Contains(stderr.String(), "deadline exceeded") {
		t.Fatalf("expected deadline error, got %q", stderr.String())
	}
}

func TestReportContextErrorRecognizesWrappedErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		err      error
		exitCode int
		message  string
	}{
		{
			name:     "wrapped cancellation",
			err:      fmt.Errorf("git fetch: %w", context.Canceled),
			exitCode: exitInterrupted,
			message:  "interrupted\n",
		},
		{
			name:     "wrapped deadline",
			err:      fmt.Errorf("git fetch: %w", context.DeadlineExceeded),
			exitCode: exitFailure,
			message:  "deadline exceeded\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			code, handled := reportContextError(tt.err, &stderr)

			if !handled {
				t.Fatal("expected context error to be handled")
			}

			if code != tt.exitCode {
				t.Fatalf(
					"expected exit code %d, got %d",
					tt.exitCode,
					code,
				)
			}

			if stderr.String() != tt.message {
				t.Fatalf(
					"expected stderr %q, got %q",
					tt.message,
					stderr.String(),
				)
			}
		})
	}
}

func TestReportContextErrorIgnoresUnrelatedErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "nil error",
			err:  nil,
		},
		{
			name: "git error",
			err:  errors.New("git fetch failed"),
		},
		{
			name: "configuration error",
			err:  errors.New("invalid configuration"),
		},
		{
			name: "matching cancellation message",
			err:  errors.New("context canceled"),
		},
		{
			name: "matching deadline message",
			err:  errors.New("context deadline exceeded"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			_, handled := reportContextError(tt.err, &stderr)

			if handled {
				t.Fatal("expected error to remain unhandled")
			}

			if stderr.Len() != 0 {
				t.Fatalf(
					"expected empty stderr, got %q",
					stderr.String(),
				)
			}
		})
	}
}

func TestReportContextErrorPreservesJoinedCleanupError(t *testing.T) {
	t.Parallel()

	cleanupErr := &git.CleanupError{
		Err: errors.New("private-cleanup-marker"),
	}

	err := errors.Join(context.Canceled, cleanupErr)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != exitInterrupted {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitInterrupted,
			code,
		)
	}

	const expected = "interrupted\n" +
		"temporary reference cleanup failed\n"

	if stderr.String() != expected {
		t.Fatal("expected only safe interruption and cleanup diagnostics")
	}
}

func TestReportContextErrorSuppressesInterruptedGitCommand(t *testing.T) {
	t.Parallel()

	err := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%w: %w",
			context.Canceled,
			errors.New("private-git-diagnostic"),
		),
	}

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != exitInterrupted {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitInterrupted,
			code,
		)
	}

	const expected = "interrupted\n"

	if stderr.String() != expected {
		t.Fatal("unexpected Git diagnostic exposed during interruption")
	}
}

func TestReportContextErrorPreservesWrappedJoinedErrors(t *testing.T) {
	t.Parallel()

	cleanupErr := &git.CleanupError{
		Err: errors.New("private-cleanup-marker"),
	}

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

	if code != exitInterrupted {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitInterrupted,
			code,
		)
	}

	const expected = "interrupted\n" +
		"temporary reference cleanup failed\n"

	if stderr.String() != expected {
		t.Fatal("expected safe wrapped cleanup diagnostics")
	}
}

func TestReportContextErrorPreservesDeadlineCleanupError(t *testing.T) {
	t.Parallel()

	cleanupErr := &git.CleanupError{
		Err: errors.New("private-cleanup-marker"),
	}

	err := errors.Join(
		fmt.Errorf("git fetch: %w", context.DeadlineExceeded),
		fmt.Errorf("cleanup: %w", cleanupErr),
	)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			code,
		)
	}

	const expected = "deadline exceeded\n" +
		"temporary reference cleanup failed\n"

	if stderr.String() != expected {
		t.Fatal("expected safe deadline and cleanup diagnostics")
	}
}

func TestReportContextErrorPreservesCleanupDeadlineExceeded(t *testing.T) {
	t.Parallel()

	fetchErr := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%w: %w",
			context.Canceled,
			errors.New("private-fetch-marker"),
		),
	}

	cleanupErr := &git.CleanupError{
		Err: context.DeadlineExceeded,
	}

	err := errors.Join(fetchErr, cleanupErr)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != exitInterrupted {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitInterrupted,
			code,
		)
	}

	const expected = "interrupted\n" +
		"temporary reference cleanup failed\n"

	if stderr.String() != expected {
		t.Fatal("expected safe cleanup deadline diagnostic")
	}
}

func TestReportContextErrorIgnoresStandaloneCleanupDeadline(
	t *testing.T,
) {
	t.Parallel()

	cleanupErr := &git.CleanupError{
		Err: context.DeadlineExceeded,
	}

	err := errors.Join(nil, cleanupErr)

	var stderr bytes.Buffer

	_, handled := reportContextError(err, &stderr)

	if handled {
		t.Fatal("expected cleanup failure to remain unhandled")
	}

	if stderr.Len() != 0 {
		t.Fatalf(
			"expected empty stderr, got %q",
			stderr.String(),
		)
	}
}

func TestReportContextErrorProtectsIndependentFailures(t *testing.T) {
	t.Parallel()

	private := errors.New("private-diagnostic-marker")

	command := &git.CommandError{
		Command: "fetch",
		Err:     private,
	}

	cleanup := &git.CleanupError{
		Err: command,
	}

	err := errors.Join(
		context.DeadlineExceeded,
		fmt.Errorf("private wrapper: %w", cleanup),
		errors.Join(command, private, cleanup),
	)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected deadline error to be handled")
	}

	if code != exitFailure {
		t.Fatalf(
			"expected exit code %d, got %d",
			exitFailure,
			code,
		)
	}

	const expected = "deadline exceeded\n" +
		"temporary reference cleanup failed\n" +
		"additional operation failed\n"

	if stderr.String() != expected {
		t.Fatal("expected only safe diagnostics once per failure category")
	}
}

func TestAdditionalDiagnosticsIgnoresNil(t *testing.T) {
	t.Parallel()

	var diagnostics additionalDiagnostics

	diagnostics.collect(nil)

	if diagnostics.cleanup {
		t.Error("unexpected cleanup diagnostic")
	}

	if diagnostics.other {
		t.Error("unexpected additional diagnostic")
	}
}

// TestReportContextErrorExplainsFetchTimeout verifies that a
// fetch deadline produces actionable, confidential diagnostics.
func TestReportContextErrorExplainsFetchTimeout(t *testing.T) {
	t.Parallel()

	const sensitive = "private-network-diagnostic-marker"

	err := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%s: %w",
			sensitive,
			context.DeadlineExceeded,
		),
	}

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected fetch timeout to be handled")
	}

	if code != exitFailure {
		t.Fatalf("expected exit code %d, got %d", exitFailure, code)
	}

	if strings.Contains(stderr.String(), sensitive) {
		t.Fatal("sensitive fetch diagnostic exposed")
	}

	const expected = "Fetching the remote branch timed out.\n" +
		"Check your network connection and try again.\n"

	if stderr.String() != expected {
		t.Fatalf(
			"expected diagnostic %q, got %q",
			expected,
			stderr.String(),
		)
	}
}
