package git

import (
	"context"
	"strings"
)

// ResolveTree returns the tree identifier associated with a Git revision.
func (r *Repository) ResolveTree(
	ctx context.Context,
	revision string,
) (string, error) {
	return r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		revision+"^{tree}",
	)
}

// ResolveSubtree returns the tree identifier of a directory
// within the specified Git revision.
func (r *Repository) ResolveSubtree(
	ctx context.Context,
	revision string,
	prefix string,
) (string, error) {
	if strings.TrimSpace(revision) == "" {
		return "", ErrEmptyRevision
	}

	if strings.TrimSpace(prefix) == "" {
		return "", ErrEmptyPrefix
	}

	object, err := r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		revision+":"+prefix,
	)
	if err != nil {
		return "", err
	}

	return r.ResolveTree(ctx, object)
}
