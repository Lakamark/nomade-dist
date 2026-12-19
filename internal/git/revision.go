package git

import (
	"context"
	"fmt"
)

// Head returns the commit identifier currently referenced by HEAD.
func (r *Repository) Head(ctx context.Context) (string, error) {
	return r.Run(ctx, "rev-parse", "--verify", "HEAD^{commit}")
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
