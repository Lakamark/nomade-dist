package cli

import (
	"context"
	"errors"
	"io"

	"github.com/Lakamark/nomade-dist/internal/git"
)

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
