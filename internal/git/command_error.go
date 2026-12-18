package git

import "fmt"

// CommandError represents a failed Git command
// and preserves its underlying error.
type CommandError struct {
	Command string
	Err     error
}

// Error returns a human-readable description of the failure.
func (e *CommandError) Error() string {
	return fmt.Sprintf("git %s failed: %v", e.Command, e.Err)
}

// Unwrap returns the underlying error.
func (e *CommandError) Unwrap() error {
	return e.Err
}
