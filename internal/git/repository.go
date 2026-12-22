package git

import "time"

const (
	// defaultFetchTimeout limits the duration of a Git fetch operation.
	defaultFetchTimeout = 30 * time.Second

	// defaultPushTimeout limits the duration of a Git push operation.
	defaultPushTimeout = 120 * time.Second
)

// Repository executes Git commands in a working directory.
type Repository struct {
	directory    string
	fetchTimeout time.Duration
	pushTimeout  time.Duration
}

// NewRepository creates a Git repository command runner.
func NewRepository(directory string) *Repository {
	return &Repository{
		directory:    directory,
		fetchTimeout: defaultFetchTimeout,
		pushTimeout:  defaultPushTimeout,
	}
}
