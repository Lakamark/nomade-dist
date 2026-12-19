package distribution_test

import (
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

// Ensure that the Git repository satisfies the distribution contract.
var _ distribution.Repository = (*git.Repository)(nil)
