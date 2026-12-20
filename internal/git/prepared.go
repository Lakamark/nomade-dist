package git

import (
	"context"
	"fmt"
	"strings"
)

// CreatePreparedRef pins an extracted commit without touching the checkout.
// An empty expected old value makes the operation create-only.
func (r *Repository) CreatePreparedRef(ctx context.Context, name, commit string) (string, error) {
	if name == "" || strings.ContainsAny(name, "/\\\x00") {
		return "", fmt.Errorf("invalid preparation name %q", name)
	}

	ref := "refs/nomadrelay/prepared/" + name
	resolved, err := r.ResolveCommit(ctx, commit)
	if err != nil {
		return "", err
	}
	if resolved != commit {
		return "", fmt.Errorf("expected a full commit ID for %s", ref)
	}

	_, err = r.Run(ctx, "update-ref", "--no-deref", ref, resolved, "")
	if err != nil {
		return "", fmt.Errorf("create %s: %w", ref, err)
	}

	return ref, nil
}
