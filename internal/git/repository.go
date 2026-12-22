package git

import "time"

// defaultFetchTimeout limits the duration of a Git fetch operation.
const defaultFetchTimeout = 30 * time.Second

// Repository executes Git commands in a working directory.
type Repository struct {
	directory    string
	fetchTimeout time.Duration
}

// NewRepository creates a Git repository command runner.
func NewRepository(directory string) *Repository {
	return &Repository{
		directory:    directory,
		fetchTimeout: defaultFetchTimeout,
	}
}
