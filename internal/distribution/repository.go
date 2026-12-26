package distribution

import "context"

// Repository defines the Git operations required
// to inspect package distributions.
type Repository interface {
	IsShallow(ctx context.Context) (bool, error)

	ResolveCommit(
		ctx context.Context,
		revision string,
	) (string, error)

	FetchBranch(
		ctx context.Context,
		remote string,
		branch string,
	) (string, error)

	// IsRemoteEmpty reports whether an accessible remote
	// repository advertises no references.
	IsRemoteEmpty(
		ctx context.Context,
		remote string,
	) (bool, error)

	MergeBase(
		ctx context.Context,
		left string,
		right string,
	) (string, bool, error)

	ResolveTree(
		ctx context.Context,
		revision string,
	) (string, error)
}
