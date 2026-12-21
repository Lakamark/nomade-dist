package workflow

import (
	"context"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// Inspect compares the extracted package with its distribution
// and returns the exact remote revision used for comparison.
func (b *PackageBuilder) Inspect(
	ctx context.Context,
	snapshot git.Preparation,
) (distribution.Status, string, error) {
	inspector := distribution.NewInspector(b.repository)

	return inspector.InspectRemoteWithCommit(
		ctx,
		snapshot.Commit,
		snapshot.Remote,
		snapshot.Branch,
	)
}
