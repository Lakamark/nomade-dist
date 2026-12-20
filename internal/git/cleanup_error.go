package git

import "fmt"

// CleanupError represents a failed cleanup operation
// and preserves its underlying error.
type CleanupError struct {
	Err error
}

// Error returns a human-readable description of the failure.
func (e *CleanupError) Error() string {
	return fmt.Sprintf("cleanup failed: %v", e.Err)
}

// Unwrap returns the underlying error.
func (e *CleanupError) Unwrap() error {
	return e.Err
}
