package git

import "context"

// IsAncestor reports whether ancestor is an ancestor
// of descendant in the Git commit history.
func (r *Repository) IsAncestor(
	ctx context.Context,
	ancestor string,
	descendant string,
) (bool, error) {
	if err := validateRevisions(ancestor, descendant); err != nil {
		return false, err
	}

	_, err := r.Run(
		ctx,
		"merge-base",
		"--is-ancestor",
		"--",
		ancestor,
		descendant,
	)
	if err == nil {
		return true, nil
	}

	if hasExitCode(ctx, err, 1) {
		return false, nil
	}

	return false, err
}

// MergeBase returns a best common ancestor of two Git revisions.
//
// When the revisions have unrelated histories, it returns
// an empty commit identifier, false and no error.
func (r *Repository) MergeBase(
	ctx context.Context,
	left string,
	right string,
) (string, bool, error) {
	if err := validateRevisions(left, right); err != nil {
		return "", false, err
	}

	commit, err := r.Run(
		ctx,
		"merge-base",
		"--",
		left,
		right,
	)
	if err == nil {
		return commit, true, nil
	}

	if hasExitCode(ctx, err, 1) {
		return "", false, nil
	}

	return "", false, err
}
