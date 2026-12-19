package git

// Repository executes Git commands in a working directory.
type Repository struct {
	directory string
}

// NewRepository creates a Git repository command runner.
func NewRepository(directory string) *Repository {
	return &Repository{
		directory: directory,
	}
}
