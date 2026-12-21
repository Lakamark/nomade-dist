package workflow

import (
	"context"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// Prepare creates a local preparation when an update is available.
func (b *PackageBuilder) Prepare(
	ctx context.Context,
	snapshot git.Preparation,
	status distribution.Status,
	target string,
) (string, error) {
	create, err := status.ShouldPrepare()
	if err != nil {
		return "", err
	}

	if !create {
		return "", nil
	}

	return b.repository.CreatePreparedRef(ctx, snapshot, target)
}
