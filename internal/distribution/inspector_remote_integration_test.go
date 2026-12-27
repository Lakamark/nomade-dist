package distribution_test

import (
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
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

func TestInspectorInspectRemoteReturnsUnrelatedForIndependentGitHistories(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := newGitFixture(t)
	remote.StageFile("README.md", "Independent distribution\n")
	remote.CreateCommit("Initial distribution commit")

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

	if status != distribution.Unrelated {
		t.Fatalf("expected Unrelated, got %s", status)
	}
}

func TestInspectorInspectRemoteReturnsUnrelatedForIdenticalTreesWithoutCommonHistory(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := newGitFixture(t)
	remote.StageFile("README.md", "NomadRelay Core\n")
	remote.CreateCommit("Independent distribution commit")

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

	if status != distribution.Unrelated {
		t.Fatalf("expected Unrelated, got %s", status)
	}
}

func TestInspectorInspectRemotePreservesFetchCommandError(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := filepath.Join(t.TempDir(), "missing-repository")

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"main",
		remote,
		"main",
	)

	if err == nil {
		t.Fatal("expected Git command error")
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %s", status)
	}

	var commandError *git.CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected *git.CommandError, got %T: %v", err, err)
	}

	if commandError.Command != "fetch" {
		t.Fatalf("expected fetch, got %q", commandError.Command)
	}

	var exitError *exec.ExitError

	if !errors.As(err, &exitError) {
		t.Fatalf("expected *exec.ExitError, got %v", err)
	}

	if exitError.ExitCode() == 0 {
		t.Fatal("expected a non-zero Git exit code")
	}
}

func TestInspectorInspectRemoteRejectsShallowGitRepository(
	t *testing.T,
) {
	t.Parallel()

	remote := newGitFixture(t)
	remote.StageFile("README.md", "NomadRelay Core\n")
	remote.CreateCommit("Initial package commit")

	remote.StageFile("README.md", "Updated NomadRelay Core\n")
	remote.CreateCommit("Update package")

	local := remote.ShallowClone()

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)

	if !errors.Is(err, distribution.ErrShallowRepository) {
		t.Fatalf("expected ErrShallowRepository, got %v", err)
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %s", status)
	}
}

func TestInspectorInspectRemotePreservesExtractedCommitResolutionErrorWithGit(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := filepath.Join(t.TempDir(), "missing-repository")

	inspector := distribution.NewInspector(local.Repository)

	status, err := inspector.InspectRemote(
		context.Background(),
		"missing-extracted",
		remote,
		"main",
	)

	if err == nil {
		t.Fatal("expected Git command error")
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %s", status)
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

func TestInspectorInspectRemoteReturnsDivergedForDivergentGitHistories(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Core\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()

	local.StageFile("README.md", "Local package changes\n")
	local.CreateCommit("Update local package")

	remote.StageFile("README.md", "Remote distribution changes\n")
	remote.CreateCommit("Update remote distribution")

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

	if status != distribution.Diverged {
		t.Fatalf("expected Diverged, got %s", status)
	}
}

func TestInspectorInspectRemoteReturnsNotInitializedForEmptyRepository(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Toolkit\n")
	local.CreateCommit("Initial package commit")

	remote := newGitFixture(t)

	inspector := distribution.NewInspector(local.Repository)

	status, commit, err := inspector.InspectRemoteWithCommit(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected empty repository inspection error: %v", err)
	}

	if status != distribution.NotInitialized {
		t.Fatalf("expected NotInitialized, got %s", status)
	}

	if commit != "" {
		t.Fatalf("expected no remote commit, got %q", commit)
	}
}

func TestInspectorInspectRemoteRejectsMissingBranchInNonEmptyRepository(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Toolkit\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()

	inspector := distribution.NewInspector(local.Repository)

	status, commit, err := inspector.InspectRemoteWithCommit(
		context.Background(),
		"main",
		remote.directory,
		"missing-branch",
	)

	if err == nil {
		t.Fatal("expected an error for a missing remote branch")
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %s", status)
	}

	if commit != "" {
		t.Fatalf("expected no remote commit, got %q", commit)
	}

	var commandError *git.CommandError

	if !errors.As(err, &commandError) {
		t.Fatalf("expected a Git command error, got %T: %v", err, err)
	}

	if commandError.Command != "fetch" {
		t.Fatalf("expected fetch error, got %q", commandError.Command)
	}
}

func TestInspectorInspectRemoteRejectsInvalidBranchInEmptyRepository(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Toolkit\n")
	local.CreateCommit("Initial package commit")

	remote := newGitFixture(t)

	inspector := distribution.NewInspector(local.Repository)

	status, commit, err := inspector.InspectRemoteWithCommit(
		context.Background(),
		"main",
		remote.directory,
		"invalid..branch",
	)

	if !errors.Is(err, git.ErrInvalidBranch) {
		t.Fatalf("expected ErrInvalidBranch, got %v", err)
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %s", status)
	}

	if commit != "" {
		t.Fatalf("expected no remote commit, got %q", commit)
	}
}

// failingRemoteProbeRepository delegates regular Git operations
// to a real repository while simulating a failed remote probe.
type failingRemoteProbeRepository struct {
	distribution.Repository
	probeErr   error
	probeCalls int
}

// IsRemoteEmpty simulates a failure during remote discovery.
func (r *failingRemoteProbeRepository) IsRemoteEmpty(
	ctx context.Context,
	remote string,
) (bool, error) {
	r.probeCalls++

	return false, r.probeErr
}

func TestInspectorInspectRemotePreservesRemoteProbeError(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Toolkit\n")
	local.CreateCommit("Initial package commit")

	remote := newGitFixture(t)

	expected := errors.New("remote inspection interrupted")

	repository := &failingRemoteProbeRepository{
		Repository: local.Repository,
		probeErr:   expected,
	}

	inspector := distribution.NewInspector(repository)

	status, commit, err := inspector.InspectRemoteWithCommit(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)

	if !errors.Is(err, expected) {
		t.Fatalf("expected remote probe error, got %v", err)
	}

	if status != distribution.Unknown {
		t.Fatalf("expected Unknown, got %s", status)
	}

	if commit != "" {
		t.Fatalf("expected no remote commit, got %q", commit)
	}

	if repository.probeCalls != 1 {
		t.Fatalf(
			"expected exactly one remote probe, got %d",
			repository.probeCalls,
		)
	}
}

func TestInspectorInspectRemoteSkipsProbeAfterSuccessfulFetch(
	t *testing.T,
) {
	t.Parallel()

	local := newGitFixture(t)
	local.StageFile("README.md", "NomadRelay Toolkit\n")
	local.CreateCommit("Initial package commit")

	remote := local.Clone()

	repository := &failingRemoteProbeRepository{
		Repository: local.Repository,
		probeErr:   errors.New("unexpected remote probe"),
	}

	inspector := distribution.NewInspector(repository)

	status, commit, err := inspector.InspectRemoteWithCommit(
		context.Background(),
		"main",
		remote.directory,
		"main",
	)

	if err != nil {
		t.Fatalf("unexpected inspection error: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected UpToDate, got %s", status)
	}

	if commit == "" {
		t.Fatal("expected a resolved remote commit")
	}

	if repository.probeCalls != 0 {
		t.Fatalf(
			"expected no remote probes, got %d",
			repository.probeCalls,
		)
	}
}
