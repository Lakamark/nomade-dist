package git

import "context"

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

	sourceCommit, err := r.ResolveCommit(ctx, revision)
	if err != nil {
		return "", err
	}

	cached, found, err := r.readSubtreeCache(
		ctx,
		sourceCommit,
		prefix,
	)
	if err != nil {
		return "", err
	}

	if found {
		if err := r.validateSubtreeCache(ctx, sourceCommit, prefix, cached); err != nil {
			return "", err
		}

		return cached, nil
	}

	extracted, err := r.splitResolvedSubtree(ctx, sourceCommit, prefix)
	if err != nil {
		return "", err
	}

	if err := r.validateSubtreeCache(ctx, sourceCommit, prefix, extracted); err != nil {
		return "", err
	}

	if err := r.writeSubtreeCache(ctx, sourceCommit, prefix, extracted); err != nil {
		return "", err
	}

	return extracted, nil
}
