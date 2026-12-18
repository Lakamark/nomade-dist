package git

import (
	"context"
	"testing"
)

// newTestRepository creates an isolated Git repository.
func newTestRepository(t *testing.T) *Repository {
	t.Helper()

	repository := NewRepository(t.TempDir())

	_, err := repository.Run(
		context.Background(),
		"init",
		"--initial-branch=main",
	)
	if err != nil {
		t.Fatalf("unable to initialize repository: %v", err)
	}

	return repository
}

// createTestCommit creates an empty commit with a local test identity.
func createTestCommit(
	t *testing.T,
	repository *Repository,
	message string,
) {
	t.Helper()

	_, err := repository.Run(
		context.Background(),
		"-c", "user.name=NomadRelay Tests",
		"-c", "user.email=tests@example.com",
		"-c", "commit.gpgSign=false",
		"commit",
		"--allow-empty",
		"-m", message,
	)
	if err != nil {
		t.Fatalf("unable to create commit: %v", err)
	}
}
