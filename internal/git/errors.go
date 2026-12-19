package git

import "errors"

var (
	// ErrEmptyRevision indicates that a Git revision was not provided.
	ErrEmptyRevision = errors.New("git revision must not be empty")

	// ErrEmptyPrefix indicates that a subtree prefix was not provided.
	ErrEmptyPrefix = errors.New("subtree prefix must not be empty")
)
