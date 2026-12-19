package distribution_test

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
	"github.com/Lakamark/nomad-relay-dist/internal/git"
)

func TestInspectorReturnsUpToDateForIdenticalGitCommits(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)
	fixture.CreateCommit("Initial commit")
	fixture.CreateBranch("distribution")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %v", status)
	}
}

func TestInspectorReturnsUpToDateForIdenticalGitTrees(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)
	fixture.CreateCommit("Initial commit")
	fixture.CreateBranch("distribution")
	fixture.CreateCommit("Empty commit")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %v", status)
	}
}

func TestInspectorReturnsUpdateAvailableForNewerExtractedCommit(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)
	fixture.CreateCommit("Initial commit")
	fixture.CreateBranch("distribution")
	fixture.StageFile("README.md", "NomadRelay Core\n")
	fixture.CreateCommit("Add README")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable, got %v", status)
	}
}

func TestInspectorReturnsDistributionAheadForNewerDistributionCommit(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)
	fixture.CreateCommit("Initial commit")
	fixture.CreateAndSwitchBranch("distribution")
	fixture.StageFile("README.md", "NomadRelay Core\n")
	fixture.CreateCommit("Add README")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.DistributionAhead {
		t.Fatalf("expected DistributionAhead, got %v", status)
	}
}

func TestInspectorReturnsDivergedForDivergentGitHistories(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)
	fixture.CreateCommit("Initial commit")

	fixture.CreateAndSwitchBranch("distribution")
	fixture.StageFile("README.md", "Distribution changes\n")
	fixture.CreateCommit("Update distribution")

	fixture.SwitchBranch("main")
	fixture.StageFile("README.md", "Extracted changes\n")
	fixture.CreateCommit("Update extracted package")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.Diverged {
		t.Fatalf("expected Diverged, got %v", status)
	}
}

func TestInspectorReturnsUnrelatedForIndependentGitHistories(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)

	fixture.StageFile("README.md", "Extracted package\n")
	fixture.CreateCommit("Initial extracted package")

	fixture.CreateOrphanBranch("distribution")
	fixture.StageFile("README.md", "Independent distribution\n")
	fixture.CreateCommit("Initial distribution")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.Unrelated {
		t.Fatalf("expected Unrelated, got %v", status)
	}
}

func TestInspectorReturnsUnrelatedForIndependentGitHistoriesWithIdenticalTrees(t *testing.T) {
	t.Parallel()

	fixture := newGitFixture(t)

	fixture.StageFile("README.md", "NomadRelay Core\n")
	fixture.CreateCommit("Initial extracted package")

	fixture.CreateOrphanBranch("distribution")
	fixture.StageFile("README.md", "NomadRelay Core\n")
	fixture.CreateCommit("Initial distribution")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"distribution",
	)
	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.Unrelated {
		t.Fatalf("expected Unrelated, got %v", status)
	}
}

func TestInspectorRejectsShallowGitRepository(t *testing.T) {
	t.Parallel()

	source := newGitFixture(t)
	source.CreateCommit("Initial commit")
	source.CreateCommit("Second commit")

	clone := source.ShallowClone()

	inspector := distribution.NewInspector(clone.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"HEAD",
		"HEAD",
	)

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

			fixture := newGitFixture(t)
			fixture.CreateCommit("Initial commit")

			inspector := distribution.NewInspector(fixture.Repository)

			status, err := inspector.Inspect(
				context.Background(),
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

	fixture := newGitFixture(t)
	fixture.CreateCommit("Initial commit")

	inspector := distribution.NewInspector(fixture.Repository)

	status, err := inspector.Inspect(
		context.Background(),
		"main",
		"missing-distribution",
	)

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
