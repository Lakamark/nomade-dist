package workflow

import "github.com/Lakamark/nomade-dist/internal/git"

// PackageBuilder coordinates package distribution operations.
type PackageBuilder struct {
	repository *git.Repository
}

// NewPackageBuilder creates a builder for the given repository.
func NewPackageBuilder(repository *git.Repository) *PackageBuilder {
	return &PackageBuilder{
		repository: repository,
	}
}
