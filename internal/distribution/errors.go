package distribution

import "errors"

var (
	// ErrShallowRepository indicates that distribution inspection
	// requires a complete repository history.
	ErrShallowRepository = errors.New(
		"distribution inspection requires a complete repository history",
	)
)
