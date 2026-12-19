package git

import (
	"context"
	"errors"
	"os/exec"
)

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

	var exitError *exec.ExitError

	if errors.As(err, &exitError) &&
		exitError.ExitCode() == 1 &&
		ctx.Err() == nil {
		return false, nil
	}

	return false, err
}
