package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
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

	if exitCode != 130 {
		t.Fatalf(
			"expected exit code 130, got %d: %s",
			exitCode,
			stderr.String(),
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

	if exitCode != 1 {
		t.Fatalf(
			"expected exit code 1, got %d: %s",
			exitCode,
			stderr.String(),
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
			exitCode: 130,
			message:  "interrupted\n",
		},
		{
			name:     "wrapped deadline",
			err:      fmt.Errorf("git fetch: %w", context.DeadlineExceeded),
			exitCode: 1,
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
				t.Fatalf("expected exit code %d, got %d", tt.exitCode, code)
			}

			if stderr.String() != tt.message {
				t.Fatalf("expected stderr %q, got %q",
					tt.message, stderr.String())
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
				t.Fatalf("expected empty stderr, got %q", stderr.String())
			}
		})
	}
}

func TestReportContextErrorPreservesJoinedCleanupError(t *testing.T) {
	t.Parallel()

	cleanupErr := errors.New("unable to remove temporary reference")

	err := errors.Join(context.Canceled, cleanupErr)

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != 130 {
		t.Fatalf("expected exit code 130, got %d", code)
	}

	output := stderr.String()

	if !strings.Contains(output, "interrupted") {
		t.Fatalf("expected interruption message, got %q", output)
	}

	if !strings.Contains(output, cleanupErr.Error()) {
		t.Fatalf("expected cleanup error, got %q", output)
	}
}

func TestReportContextErrorSuppressesInterruptedGitCommand(t *testing.T) {
	t.Parallel()

	err := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%w: %w",
			context.Canceled,
			errors.New("exit status 1"),
		),
	}

	var stderr bytes.Buffer

	code, handled := reportContextError(err, &stderr)

	if !handled {
		t.Fatal("expected context error to be handled")
	}

	if code != 130 {
		t.Fatalf("expected exit code 130, got %d", code)
	}

	const expected = "interrupted\n"

	if stderr.String() != expected {
		t.Fatalf("expected stderr %q, got %q", expected, stderr.String())
	}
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

func TestReportContextErrorPreservesCleanupDeadlineExceeded(t *testing.T) {
	t.Parallel()

	fetchErr := &git.CommandError{
		Command: "fetch",
		Err: fmt.Errorf(
			"%w: %w",
			context.Canceled,
			errors.New("exit status 1"),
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

	if code != 130 {
		t.Fatalf("expected exit code 130, got %d", code)
	}

	expected := "interrupted\n" + cleanupErr.Error() + "\n"

	if stderr.String() != expected {
		t.Fatalf("expected stderr %q, got %q", expected, stderr.String())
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
		t.Fatalf("expected empty stderr, got %q", stderr.String())
	}
}
