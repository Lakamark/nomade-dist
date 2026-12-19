package distribution_test

import (
	"context"
	"errors"
	"os/exec"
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

func TestInspectorReturnsDistributionAheadForNewerDistributionCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)
	testutil.CreateCommit(t, repository, "Initial commit")

	_, err := repository.Run(ctx, "switch", "-c", "distribution")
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

	if status != distribution.DistributionAhead {
		t.Fatalf("expected DistributionAhead, got %v", status)
	}
}

func TestInspectorReturnsDivergedForDivergentGitHistories(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)
	testutil.CreateCommit(t, repository, "Initial commit")

	_, err := repository.Run(ctx, "switch", "-c", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"Distribution changes\n",
	)

	testutil.CreateCommit(t, repository, "Update distribution")

	_, err = repository.Run(ctx, "switch", "main")
	if err != nil {
		t.Fatalf("unable to switch to main branch: %v", err)
	}

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"Extracted changes\n",
	)

	testutil.CreateCommit(t, repository, "Update extracted package")

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "distribution")
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.Diverged {
		t.Fatalf("expected Diverged, got %v", status)
	}
}

func TestInspectorReturnsUnrelatedForIndependentGitHistories(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"Extracted package\n",
	)

	testutil.CreateCommit(t, repository, "Initial extracted package")

	_, err := repository.Run(ctx, "switch", "--orphan", "distribution")
	if err != nil {
		t.Fatalf("unable to create orphan branch: %v", err)
	}

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"Independent distribution\n",
	)

	testutil.CreateCommit(t, repository, "Initial distribution")

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "distribution")
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.Unrelated {
		t.Fatalf("expected Unrelated, got %v", status)
	}
}

func TestInspectorReturnsUnrelatedForIndependentGitHistoriesWithIdenticalTrees(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	directory := t.TempDir()
	repository := git.NewRepository(directory)

	testutil.InitRepository(t, repository)

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"NomadRelay Core\n",
	)

	testutil.CreateCommit(t, repository, "Initial extracted package")

	_, err := repository.Run(ctx, "switch", "--orphan", "distribution")
	if err != nil {
		t.Fatalf("unable to create orphan branch: %v", err)
	}

	testutil.StageFile(
		t,
		repository,
		directory,
		"README.md",
		"NomadRelay Core\n",
	)

	testutil.CreateCommit(t, repository, "Initial distribution")

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "distribution")
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.Unrelated {
		t.Fatalf("expected Unrelated, got %v", status)
	}
}

func TestInspectorRejectsShallowGitRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	source := git.NewRepository(t.TempDir())

	testutil.InitRepository(t, source)
	testutil.CreateCommit(t, source, "Initial commit")
	testutil.CreateCommit(t, source, "Second commit")

	directory := t.TempDir()

	_, err := source.Run(
		ctx,
		"clone",
		"--no-local",
		"--depth=1",
		".",
		directory,
	)
	if err != nil {
		t.Fatalf("unable to clone shallow repository: %v", err)
	}

	repository := git.NewRepository(directory)
	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "HEAD", "HEAD")

	if !errors.Is(err, distribution.ErrShallowRepository) {
		t.Fatalf("expected ErrShallowRepository, got %v", err)
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %v", status)
	}
}

func TestInspectorRejectsInvalidGitRevisions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		extracted    string
		distribution string
	}{
		{
			name:         "invalid extracted revision",
			extracted:    "missing-extracted",
			distribution: "main",
		},
		{
			name:         "invalid distribution revision",
			extracted:    "main",
			distribution: "missing-distribution",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			repository := git.NewRepository(t.TempDir())

			testutil.InitRepository(t, repository)
			testutil.CreateCommit(t, repository, "Initial commit")

			inspector := distribution.NewInspector(repository)

			status, err := inspector.Inspect(
				ctx,
				tt.extracted,
				tt.distribution,
			)

			if err == nil {
				t.Fatal("expected revision resolution error")
			}

			if status != distribution.Unknown {
				t.Fatalf("expected Unknown, got %v", status)
			}
		})
	}
}

func TestInspectorPreservesOriginalGitCommandError(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repository := git.NewRepository(t.TempDir())

	testutil.InitRepository(t, repository)
	testutil.CreateCommit(t, repository, "Initial commit")

	inspector := distribution.NewInspector(repository)

	status, err := inspector.Inspect(ctx, "main", "missing-distribution")

	if err == nil {
		t.Fatal("expected Git command error")
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %v", status)
	}

	var commandError *git.CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected *git.CommandError, got %T: %v", err, err)
	}

	if commandError.Command != "rev-parse" {
		t.Fatalf("expected rev-parse, got %q", commandError.Command)
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected *exec.ExitError, got %v", err)
	}

	if exitError.ExitCode() == 0 {
		t.Fatal("expected a non-zero Git exit code")
	}
}
