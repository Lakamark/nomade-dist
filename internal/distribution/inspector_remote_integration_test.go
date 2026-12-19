package distribution_test

import (
	"context"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

func TestInspectorInspectRemoteReturnsUpToDateForIdenticalGitCommits(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected remote inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %s", status)
	}
}

func TestInspectorInspectRemoteReturnsUpdateAvailableForNewerLocalCommit(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "Initial package content\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()

	local.StageFile("README.md", "Updated package content\n")
	local.CreateCommit("Update package")

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected remote inspection error: %v", err)
	}

	if status != distribution.UpdateAvailable {
		t.Fatalf("expected UpdateAvailable, got %s", status)
	}
}

func TestInspectorInspectRemoteReturnsDistributionAheadForNewerRemoteCommit(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "Initial package content\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()

	remote.StageFile("README.md", "Updated distribution content\n")
	remote.CreateCommit("Update distribution")

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected remote inspection error: %v", err)
	}

	if status != distribution.DistributionAhead {
		t.Fatalf("expected DistributionAhead, got %s", status)
	}
}

func TestInspectorInspectRemoteReturnsUpToDateForIdenticalGitTrees(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()
	remote.CreateCommit("Empty distribution commit")

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected remote inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %s", status)
	}
}
