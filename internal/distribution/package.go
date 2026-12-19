package distribution

import (
	"io/fs"
	"strings"
)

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
	if err := validatePackagePrefix(prefix); err != nil {
		return Package{}, err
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

// validatePackagePrefix validates a repository-relative
// package directory using Git-style path separators.
func validatePackagePrefix(prefix string) error {
	trimmed := strings.TrimSpace(prefix)

	if trimmed == "" {
		return ErrEmptyPackagePrefix
	}

	if trimmed != prefix ||
		prefix == "." ||
		strings.Contains(prefix, `\`) ||
		hasWindowsDrivePrefix(prefix) ||
		!fs.ValidPath(prefix) {
		return ErrInvalidPackagePrefix
	}

	for i := 0; i < len(prefix); i++ {
		if prefix[i] < 0x20 || prefix[i] == 0x7F {
			return ErrInvalidPackagePrefix
		}
	}

	return nil
}

// hasWindowsDrivePrefix reports whether a path starts with
// a Windows drive letter followed by a colon.
func hasWindowsDrivePrefix(path string) bool {
	if len(path) < 2 || path[1] != ':' {
		return false
	}

	letter := path[0]

	return (letter >= 'A' && letter <= 'Z') ||
		(letter >= 'a' && letter <= 'z')
}
