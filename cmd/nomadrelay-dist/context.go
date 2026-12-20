package main

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

// reportContextError reports cancellation and deadline errors
// while preserving additional joined errors.
func reportContextError(err error, stderr io.Writer) (int, bool) {
	switch {
	case hasContextError(err, context.Canceled):
		fmt.Fprintln(stderr, "interrupted")
		reportAdditionalErrors(err, stderr)

		return exitInterrupted, true

	case hasContextError(err, context.DeadlineExceeded):
		fmt.Fprintln(stderr, "deadline exceeded")
		reportAdditionalErrors(err, stderr)

		return exitFailure, true

	default:
		return 0, false
	}
}

// hasContextError checks for a context error while excluding
// failures originating from independent cleanup operations.
func hasContextError(err error, target error) bool {
	if err == nil {
		return false
	}

	if _, ok := err.(*git.CleanupError); ok {
		return false
	}

	if joined, ok := err.(interface{ Unwrap() []error }); ok {
		for _, child := range joined.Unwrap() {
			if hasContextError(child, target) {
				return true
			}
		}

		return false
	}

	if wrapped := errors.Unwrap(err); wrapped != nil {
		return hasContextError(wrapped, target)
	}

	return errors.Is(err, target)
}

// reportAdditionalErrors reports independent errors while
// preserving cleanup failures and suppressing diagnostics
// from interrupted Git commands.
func reportAdditionalErrors(err error, stderr io.Writer) {
	if err == nil {
		return
	}

	if _, ok := err.(*git.CleanupError); ok {
		fmt.Fprintln(stderr, err)

		return
	}

	if !errors.Is(err, context.Canceled) &&
		!errors.Is(err, context.DeadlineExceeded) {
		fmt.Fprintln(stderr, err)

		return
	}

	if _, ok := err.(*git.CommandError); ok {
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
