package distribution

import "strings"

// Package defines the source directory and remote distribution
// destination of a monorepo package.
type Package struct {
	prefix string
	remote string
	branch string
}

// NewPackage creates a package distribution definition.
func NewPackage(
	prefix string,
	remote string,
	branch string,
) (Package, error) {
	if strings.TrimSpace(prefix) == "" {
		return Package{}, ErrEmptyPackagePrefix
	}

	if strings.TrimSpace(remote) == "" {
		return Package{}, ErrEmptyPackageRemote
	}

	if strings.TrimSpace(branch) == "" {
		return Package{}, ErrEmptyPackageBranch
	}

	return Package{
		prefix: prefix,
		remote: remote,
		branch: branch,
	}, nil
}

// Prefix returns the repository-relative package directory.
func (p Package) Prefix() string {
	return p.prefix
}

// Remote returns the distribution repository.
func (p Package) Remote() string {
	return p.remote
}

// Branch returns the target distribution branch.
func (p Package) Branch() string {
	return p.branch
}
