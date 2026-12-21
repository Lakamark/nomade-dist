package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// inspectionDiagnostic returns a safe user-facing diagnostic
// without exposing raw Git output or repository credentials.
func inspectionDiagnostic(err error) string {
	switch {
	case errors.Is(err, git.ErrShallowRepository):
		return git.ErrShallowRepository.Error()

	case errors.Is(err, git.ErrSubtreeCacheMismatch):
		return git.ErrSubtreeCacheMismatch.Error()

	case errors.Is(err, git.ErrUnsupportedRemoteProtocol):
		return git.ErrUnsupportedRemoteProtocol.Error()

	case errors.Is(err, git.ErrInvalidRemote):
		return git.ErrInvalidRemote.Error()

	case errors.Is(err, git.ErrInvalidBranch):
		return git.ErrInvalidBranch.Error()
	}

	var cleanupErr *git.CleanupError

	if errors.As(err, &cleanupErr) {
		return "inspection failed, temporary reference cleanup failed"
	}

	var commandErr *git.CommandError

	if errors.As(err, &commandErr) {
		switch commandErr.Command {
		case "fetch":
			return "unable to fetch the remote branch"

		case "rev-parse":
			return "unable to resolve a Git revision"

		case "merge-base":
			return "unable to compare Git histories"

		case "subtree":
			return "unable to extract the package history"
		}
	}

	return "unable to inspect the package"
}

// preparationDiagnostic returns the expected preparation references
// without exposing raw Git diagnostics or conflicting reference names.
func preparationDiagnostic(packageName string) string {
	return fmt.Sprintf(
		"unable to create preparation references "+
			"refs/nomadrelay/prepared/%s and "+
			"refs/nomadrelay/preparation-meta/%s",
		packageName,
		packageName,
	)
}

// writeDiagnostic writes a best-effort diagnostic message.
//
// Diagnostic output failures must not override the original
// command failure or alter its exit code.
func writeDiagnostic(w io.Writer, args ...any) {
	_, _ = fmt.Fprintln(w, args...)
}

// writeDiagnosticf writes a formatted diagnostic message.
//
// Diagnostic output failures are intentionally ignored.
func writeDiagnosticf(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}

// configurationDiagnostic reports configuration failures
// without exposing private filesystem paths.
//
// JSON syntax errors retain their diagnostic details to help
// users correct malformed configuration documents.
func configurationDiagnostic(err error) string {
	var syntaxErr *json.SyntaxError

	if errors.As(err, &syntaxErr) {
		return fmt.Sprintf(
			"invalid configuration %s: %s",
			configurationFile,
			syntaxErr.Error(),
		)
	}

	return fmt.Sprintf(
		"unable to load %s",
		configurationFile,
	)
}
