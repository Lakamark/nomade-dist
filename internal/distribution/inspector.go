package distribution

import "context"

// Inspector determines the synchronization status
// of a package distribution.
type Inspector struct {
	repository Repository
}

// NewInspector creates a distribution inspector.
func NewInspector(repository Repository) *Inspector {
	return &Inspector{
		repository: repository,
	}
}

// Inspect compares an extracted package commit
// with its distribution commit.
//
// Both revisions are resolved once to ensure consistent
// results throughout the inspection.
func (i *Inspector) Inspect(
	ctx context.Context,
	extractedCommit string,
	distributionCommit string,
) (Status, error) {
	shallow, err := i.repository.IsShallow(ctx)
	if err != nil {
		return Unknown, err
	}

	if shallow {
		return Unknown, ErrShallowRepository
	}

	extracted, err := i.repository.ResolveCommit(ctx, extractedCommit)
	if err != nil {
		return Unknown, err
	}

	distribution, err := i.repository.ResolveCommit(ctx, distributionCommit)
	if err != nil {
		return Unknown, err
	}

	// Identical commits require no additional Git operations.
	if extracted == distribution {
		return UpToDate, nil
	}

	base, found, err := i.repository.MergeBase(
		ctx,
		extracted,
		distribution,
	)
	if err != nil {
		return Unknown, err
	}

	if !found {
		return Unrelated, nil
	}

	extractedTree, err := i.repository.ResolveTree(ctx, extracted)
	if err != nil {
		return Unknown, err
	}

	distributionTree, err := i.repository.ResolveTree(ctx, distribution)
	if err != nil {
		return Unknown, err
	}

	// Different commits may represent identical package contents.
	if extractedTree == distributionTree {
		return UpToDate, nil
	}

	// Reuse the merge base to determine synchronization direction.
	switch base {
	case distribution:
		return UpdateAvailable, nil
	case extracted:
		return DistributionAhead, nil
	default:
		return Diverged, nil
	}
}
