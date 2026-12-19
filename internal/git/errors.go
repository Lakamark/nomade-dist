package git

import "errors"

var (
	// ErrEmptyRevision indicates that a Git revision was not provided.
	ErrEmptyRevision = errors.New("git revision must not be empty")

	// ErrEmptyPrefix indicates that a subtree prefix was not provided.
	ErrEmptyPrefix = errors.New("subtree prefix must not be empty")

	// ErrShallowRepository indicates that the repository history is incomplete.
	ErrShallowRepository = errors.New("cannot extract a subtree from a shallow repository")

	// ErrSubtreeCacheMismatch indicates that the cached commit tree
	// does not match the requested source subtree.
	ErrSubtreeCacheMismatch = errors.New("cached commit tree does not match source subtree")
)
