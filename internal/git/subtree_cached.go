package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// SplitSubtreeCached extracts a package subtree while reusing
// previously validated extraction results when available.
//
// Cache entries are associated with resolved commit identifiers
// and package prefixes.
func (r *Repository) SplitSubtreeCached(
	ctx context.Context,
	revision string,
	prefix string,
) (string, error) {
	commit, _, err := r.ExtractSubtree(ctx, revision, prefix)

	return commit, err
}

// ExtractSubtree returns the validated commit and whether it came from cache.
func (r *Repository) ExtractSubtree(
	ctx context.Context,
	revision string,
	prefix string,
) (string, bool, error) {
	if err := validateSubtreeArguments(revision, prefix); err != nil {
		return "", false, err
	}

	shallow, err := r.IsShallow(ctx)
	if err != nil {
		return "", false, err
	}

	if shallow {
		return "", false, ErrShallowRepository
	}

	sourceCommit, err := r.ResolveCommit(ctx, revision)
	if err != nil {
		return "", false, err
	}

	cached, found, err := r.readSubtreeCache(
		ctx,
		sourceCommit,
		prefix,
	)
	if err != nil {
		return "", false, err
	}

	if found {
		if err := r.validateSubtreeCache(ctx, sourceCommit, prefix, cached); err != nil {
			return "", false, err
		}

		return cached, true, nil
	}

	extracted, err := r.splitResolvedSubtree(ctx, sourceCommit, prefix)
	if err != nil {
		return "", false, err
	}

	if err := r.validateSubtreeCache(ctx, sourceCommit, prefix, extracted); err != nil {
		return "", false, err
	}

	if err := r.writeSubtreeCache(ctx, sourceCommit, prefix, extracted); err != nil {
		return "", false, err
	}

	return extracted, false, nil
}

// CountDifferences counts commits unique to each resolved revision.
func (r *Repository) CountDifferences(ctx context.Context, local, remote string) (int, int, error) {
	output, err := r.Run(ctx, "rev-list", "--left-right", "--count", "--end-of-options", local+"..."+remote, "--")
	if err != nil {
		return 0, 0, err
	}

	fields := strings.Fields(output)
	if len(fields) == 2 {
		ahead, aerr := strconv.Atoi(fields[0])
		behind, berr := strconv.Atoi(fields[1])
		if aerr == nil && berr == nil && ahead >= 0 && behind >= 0 {
			return ahead, behind, nil
		}
	}

	return 0, 0, fmt.Errorf("unexpected git rev-list counts: %q", output)
}
