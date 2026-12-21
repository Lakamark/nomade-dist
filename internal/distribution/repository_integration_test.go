package distribution_test

import (
	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

// Ensure that the Git repository satisfies the distribution contract.
var _ distribution.Repository = (*git.Repository)(nil)
