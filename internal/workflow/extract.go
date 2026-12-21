package workflow

import "context"

// Extract retrieves the package history at the requested revision
// and reports whether the result came from the validated cache.
func (b *PackageBuilder) Extract(
	ctx context.Context,
	revision string,
	prefix string,
) (string, bool, error) {
	return b.repository.ExtractSubtree(ctx, revision, prefix)
}
