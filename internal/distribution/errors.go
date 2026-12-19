package distribution

import "errors"

var (
	// ErrShallowRepository indicates that distribution inspection
	// requires a complete repository history.
	ErrShallowRepository = errors.New(
		"distribution inspection requires a complete repository history",
	)
)

// ErrEmptyPackagePrefix indicates that the package prefix
// is empty or contains only whitespace.
var ErrEmptyPackagePrefix = errors.New("package prefix must not be empty")

// ErrEmptyPackageRemote indicates that the package remote
// is empty or contains only whitespace.
var ErrEmptyPackageRemote = errors.New("package remote must not be empty")

// ErrEmptyPackageBranch indicates that the package branch
// is empty or contains only whitespace.
var ErrEmptyPackageBranch = errors.New("package branch must not be empty")

// ErrInvalidPackagePrefix indicates that the package prefix
// is not a valid repository-relative directory path.
var ErrInvalidPackagePrefix = errors.New("invalid package prefix")
