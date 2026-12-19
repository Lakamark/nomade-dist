package git

import (
	"context"
	"fmt"
	"strings"
)

// Head returns the commit identifier currently referenced by HEAD.
func (r *Repository) Head(ctx context.Context) (string, error) {
	return r.ResolveCommit(ctx, "HEAD")
}

// IsShallow reports whether the repository has a shallow history.
func (r *Repository) IsShallow(ctx context.Context) (bool, error) {
	output, err := r.Run(ctx, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return false, err
	}

	switch output {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, fmt.Errorf("unexpected shallow repository state: %q", output)
	}
}

// validateRevisions rejects empty or whitespace-only Git revisions.
func validateRevisions(revisions ...string) error {
	for _, revision := range revisions {
		if strings.TrimSpace(revision) == "" {
			return ErrEmptyRevision
		}
	}

	return nil
}

// ResolveCommit resolves a Git revision to its full commit identifier.
func (r *Repository) ResolveCommit(
	ctx context.Context,
	revision string,
) (string, error) {
	if err := validateRevisions(revision); err != nil {
		return "", err
	}

	return r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		revision+"^{commit}",
	)
}
