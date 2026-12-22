package cli

import (
	"context"
	"errors"
	"io"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// additionalDiagnostics records safe diagnostic categories
// without retaining sensitive error messages.
type additionalDiagnostics struct {
	cleanup      bool
	other        bool
	fetchTimeout bool
}

// reportContextError reports cancellation and deadline errors
// without exposing raw Git or cleanup diagnostics.
func reportContextError(err error, stderr io.Writer) (int, bool) {
	var code int

	switch {
	case hasContextError(err, context.Canceled):
		code = exitInterrupted

	case hasContextError(err, context.DeadlineExceeded):
		code = exitFailure

	default:
		return 0, false
	}

	diagnostics := additionalDiagnostics{}
	diagnostics.collect(err)

	switch {
	case code == exitInterrupted:
		writeDiagnostic(stderr, "interrupted")

	case diagnostics.fetchTimeout:
		writeDiagnostic(
			stderr,
			"Fetching the remote branch timed out.",
		)
		writeDiagnostic(
			stderr,
			"Check your network connection and try again.",
		)

	default:
		writeDiagnostic(stderr, "deadline exceeded")
	}

	if diagnostics.cleanup {
		writeDiagnostic(stderr, "temporary reference cleanup failed")
	}

	if diagnostics.other {
		writeDiagnostic(stderr, "additional operation failed")
	}

	return code, true
}

// joinedError represents an error containing multiple causes.
type joinedError interface {
	Unwrap() []error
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

	if joined, ok := err.(joinedError); ok {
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

// collect identifies additional failures without exposing
// their underlying diagnostic messages.
func (d *additionalDiagnostics) collect(err error) {
	switch e := err.(type) {
	case nil:
		return

	case *git.CleanupError:
		d.cleanup = true

	case *git.CommandError:
		// An interrupted Git command may contain both a context
		// error and an exit status for the same failure.
		canceled := hasContextError(e, context.Canceled)
		expired := hasContextError(e, context.DeadlineExceeded)

		if e.Command == "fetch" && expired && !canceled {
			d.fetchTimeout = true
		}

		if !canceled && !expired {
			d.other = true
		}

	case joinedError:
		for _, child := range e.Unwrap() {
			d.collect(child)
		}

	default:
		if cause := errors.Unwrap(err); cause != nil {
			d.collect(cause)
			return
		}

		if !errors.Is(err, context.Canceled) &&
			!errors.Is(err, context.DeadlineExceeded) {
			d.other = true
		}
	}
}
