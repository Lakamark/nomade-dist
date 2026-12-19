package git

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os/exec"
)

const subtreeCacheNamespace = "refs/nomadrelay/cache/subtree/v1/"

// subtreeCacheKey returns a deterministic cache key for a
// resolved Git revision and a package prefix.
func subtreeCacheKey(revision string, prefix string) string {
	data := revision + "\x00" + prefix

	hash := sha256.Sum256([]byte(data))

	return hex.EncodeToString(hash[:])
}

// subtreeCacheReference returns the versioned Git reference
// associated with a subtree extraction.
func subtreeCacheReference(revision string, prefix string) string {
	return subtreeCacheNamespace + subtreeCacheKey(revision, prefix)
}

// readSubtreeCache looks up a cached subtree extraction.
//
// A missing reference is treated as a cache miss.
// Git failures and invalid cached commits are returned as errors.
func (r *Repository) readSubtreeCache(
	ctx context.Context,
	revision string,
	prefix string,
) (string, bool, error) {
	reference := subtreeCacheReference(revision, prefix)

	_, err := r.Run(ctx, "show-ref", "--exists", reference)
	if err != nil {
		var exitError *exec.ExitError

		if errors.As(err, &exitError) &&
			exitError.ExitCode() == 2 &&
			ctx.Err() == nil {
			return "", false, nil
		}

		return "", false, err
	}

	commit, err := r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		reference+"^{commit}",
	)
	if err != nil {
		return "", false, err
	}

	return commit, true, nil
}

// writeSubtreeCache atomically creates a subtree cache entry.
//
// Repeated writes of the same commit are accepted.
// Conflicting entries are never overwritten.
func (r *Repository) writeSubtreeCache(
	ctx context.Context,
	revision string,
	prefix string,
	commit string,
) error {
	reference := subtreeCacheReference(revision, prefix)

	resolved, err := r.Run(
		ctx,
		"rev-parse",
		"--verify",
		"--end-of-options",
		commit+"^{commit}",
	)
	if err != nil {
		return err
	}

	_, err = r.Run(
		ctx,
		"update-ref",
		"--no-deref",
		reference,
		resolved,
		"",
	)
	if err == nil {
		return nil
	}

	if ctx.Err() != nil {
		return err
	}

	existing, found, readErr := r.readSubtreeCache(
		ctx,
		revision,
		prefix,
	)
	if readErr != nil {
		return errors.Join(err, readErr)
	}

	if found && existing == resolved {
		return nil
	}

	return err
}

// validateSubtreeCache verifies that the cached commit tree
// matches the source subtree at the specified revision.
func (r *Repository) validateSubtreeCache(
	ctx context.Context,
	revision string,
	prefix string,
	commit string,
) error {
	expectedTree, err := r.ResolveSubtree(ctx, revision, prefix)
	if err != nil {
		return err
	}

	actualTree, err := r.ResolveTree(ctx, commit)
	if err != nil {
		return err
	}

	if actualTree != expectedTree {
		return ErrSubtreeCacheMismatch
	}

	return nil
}
