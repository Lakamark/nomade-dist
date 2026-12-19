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

	commit, err := r.ResolveCommit(ctx, revision)
	if err != nil {
		return "", err
	}

	return r.splitResolvedSubtree(ctx, commit, prefix)
}

// splitResolvedSubtree extracts a subtree from a resolved commit.
//
// The caller must validate the arguments, reject shallow repositories
// and resolve the source commit before calling this method.
func (r *Repository) splitResolvedSubtree(
	ctx context.Context,
	commit string,
	prefix string,
) (string, error) {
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
	if err := validateRevisions(revision); err != nil {
		return err
	}

	if strings.TrimSpace(prefix) == "" {
		return ErrEmptyPrefix
	}

	return nil
}
