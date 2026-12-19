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

func TestInspectorReturnsUpToDateForIdenticalGitTrees(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := git.NewRepository(t.TempDir())

	testutil.InitRepository(t, repository)
	testutil.CreateCommit(t, repository, "Initial commit")

	_, err := repository.Run(ctx, "branch", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	testutil.CreateCommit(t, repository, "Empty commit")

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "distribution")
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %v", status)
	}
}

func TestInspectorReturnsUpdateAvailableForNewerExtractedCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)
	testutil.CreateCommit(t, repository, "Initial commit")

	_, err := repository.Run(ctx, "branch", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"NomadRelay Core\n",
	)

	testutil.CreateCommit(t, repository, "Add README")

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "distribution")
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable, got %v", status)
	}
}
