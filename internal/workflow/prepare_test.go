package workflow

import (
	"context"
	"os"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/testutil"
)

func TestPrepareSkipsUpToDatePackage(t *testing.T) {
	t.Parallel()

	repository := git.NewRepository(t.TempDir())

	builder := NewPackageBuilder(repository)

	snapshot := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
	}

	reference, err := builder.Prepare(
		context.Background(),
		snapshot,
		distribution.UpToDate,
		"",
	)

	if err != nil {
		t.Fatalf("unexpected preparation error: %v", err)
	}

	if reference != "" {
		t.Fatalf("unexpected preparation reference: %q", reference)
	}
}

func TestPrepareRejectsUnsafeHistories(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status distribution.Status
	}{
		{
			name:   "distribution ahead",
			status: distribution.DistributionAhead,
		},
		{
			name:   "diverged histories",
			status: distribution.Diverged,
		},
		{
			name:   "unrelated histories",
			status: distribution.Unrelated,
		},
		{
			name:   "unknown status",
			status: distribution.Unknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repository := git.NewRepository(t.TempDir())
			builder := NewPackageBuilder(repository)

			snapshot := git.Preparation{
				Name:   "core",
				Prefix: "packages/core",
				Remote: "../distribution.git",
				Branch: "main",
			}

			_, expected := tt.status.ShouldPrepare()
			if expected == nil {
				t.Fatal("expected an unsafe preparation status")
			}

			reference, err := builder.Prepare(
				context.Background(),
				snapshot,
				tt.status,
				"",
			)

			if err == nil {
				t.Fatal("expected preparation rejection")
			}

			if err.Error() != expected.Error() {
				t.Fatalf("expected %v, got %v", expected, err)
			}

			if reference != "" {
				t.Fatalf("unexpected reference: %q", reference)
			}
		})
	}
}

func TestPrepareCreatesReferencesForAvailableUpdate(t *testing.T) {
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")

	ctx := context.Background()
	directory := t.TempDir()

	repository := git.NewRepository(directory)
	testutil.InitRepository(t, repository)

	builder := NewPackageBuilder(repository)

	// Create the original distribution revision.
	testutil.StageFile(t, repository, directory, "core.txt", "Version 1")
	testutil.CreateCommit(t, repository, "Initial version")

	target, err := repository.ResolveCommit(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	// Create an update on top of the original revision.
	testutil.StageFile(t, repository, directory, "core.txt", "Version 2")
	testutil.CreateCommit(t, repository, "Update core")

	commit, err := repository.ResolveCommit(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	snapshot := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: commit,
	}

	// Prepare the available update.
	reference, err := builder.Prepare(
		ctx,
		snapshot,
		distribution.UpdateAvailable,
		target,
	)
	if err != nil {
		t.Fatalf("prepare package: %v", err)
	}

	const expectedRef = "refs/nomadrelay/prepared/core"

	if reference != expectedRef {
		t.Fatalf("expected reference %q, got %q", expectedRef, reference)
	}

	// Verify the prepared commit.
	prepared, err := repository.ResolveCommit(ctx, reference)
	if err != nil {
		t.Fatalf("resolve prepared reference: %v", err)
	}

	if prepared != commit {
		t.Fatalf("expected commit %s, got %s", commit, prepared)
	}

	// Verify that the original target is preserved.
	original, err := repository.PreparedTarget(ctx, snapshot)
	if err != nil {
		t.Fatalf("read preparation metadata: %v", err)
	}

	if original != target {
		t.Fatalf("expected target %s, got %s", target, original)
	}
}
