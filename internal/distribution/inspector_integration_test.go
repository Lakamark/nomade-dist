package distribution_test

import (
	"context"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
	"github.com/Lakamark/nomad-relay-dist/internal/testutil"
)

func TestInspectorReturnsUpToDateForIdenticalGitCommits(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := git.NewRepository(t.TempDir())

	testutil.InitRepository(t, repository)
	testutil.CreateCommit(t, repository, "Initial commit")

	_, err := repository.Run(ctx, "branch", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "distribution")
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %v", status)
	}
}
