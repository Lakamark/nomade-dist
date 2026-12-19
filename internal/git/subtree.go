package git

import (
	"context"
	"strings"
)

// SplitSubtree extracts the history of a directory into
// a standalone commit without creating a local branch.
//
// Shallow repositories are rejected to prevent extraction
// from an incomplete commit history.
func (r *Repository) SplitSubtree(
	ctx context.Context,
	revision string,
	prefix string,
) (string, error) {
	if err := validateSubtreeArguments(revision, prefix); err != nil {
		return "", err
	}

	shallow, err := r.IsShallow(ctx)
	if err != nil {
		return "", err
	}

	if shallow {
		return "", ErrShallowRepository
	}

	commit, err := r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		revision+"^{commit}",
	)
	if err != nil {
		return "", err
	}

	return r.Run(
		ctx,
		"subtree",
		"split",
		"--prefix="+prefix,
		commit,
	)
}

// validateSubtreeArguments ensures that the revision and subtree
// prefix are not empty or composed entirely of whitespace.
func validateSubtreeArguments(revision string, prefix string) error {
	if strings.TrimSpace(revision) == "" {
		return ErrEmptyRevision
	}

	if strings.TrimSpace(prefix) == "" {
		return ErrEmptyPrefix
	}

	return nil
}
