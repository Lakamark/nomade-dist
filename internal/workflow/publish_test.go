package workflow

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/testutil"
)

func TestValidatePublicationRejectsChangedRemote(t *testing.T) {
	t.Parallel()

	repository := git.NewRepository(t.TempDir())
	builder := NewPackageBuilder(repository)

	snapshot := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: strings.Repeat("a", 40),
	}

	expected := strings.Repeat("b", 40)
	target := strings.Repeat("c", 40)

	err := builder.ValidatePublication(
		context.Background(),
		snapshot,
		distribution.UpdateAvailable,
		target,
		expected,
	)

	if err == nil {
		t.Fatal("expected changed remote rejection")
	}

	const want = "remote branch changed since preparation"

	if err.Error() != want {
		t.Fatalf("expected %q, got %q", want, err)
	}
}

func TestValidatePublicationRejectsUnsafeStatuses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status distribution.Status
	}{
		{
			name:   "already up to date",
			status: distribution.UpToDate,
		},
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
				Commit: strings.Repeat("a", 40),
			}

			target := strings.Repeat("b", 40)

			err := builder.ValidatePublication(
				context.Background(),
				snapshot,
				tt.status,
				target,
				target,
			)

			if err == nil {
				t.Fatal("expected publication rejection")
			}

			want := "cannot publish: " + tt.status.String()

			if err.Error() != want {
				t.Fatalf("expected %q, got %q", want, err)
			}
		})
	}
}

func TestValidatePublicationRejectsMissingPreparation(t *testing.T) {
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")

	ctx := context.Background()

	repository := git.NewRepository(t.TempDir())
	testutil.InitRepository(t, repository)

	builder := NewPackageBuilder(repository)

	snapshot := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: strings.Repeat("a", 40),
	}

	target := strings.Repeat("b", 40)

	err := builder.ValidatePublication(
		ctx,
		snapshot,
		distribution.UpdateAvailable,
		target,
		target,
	)

	if err == nil {
		t.Fatal("expected missing preparation rejection")
	}

	const want = `no local preparation for "core"`

	if !strings.Contains(err.Error(), want) {
		t.Fatalf("expected %q, got %v", want, err)
	}
}

func TestValidatePublicationRejectsChangedPreparation(t *testing.T) {
	ctx := context.Background()

	repository, _ := newTestRepository(t)
	builder := NewPackageBuilder(repository)

	createCommit := func(message string) string {
		t.Helper()

		testutil.CreateCommit(t, repository, message)

		commit, err := repository.ResolveCommit(ctx, "HEAD")
		if err != nil {
			t.Fatal(err)
		}

		return commit
	}

	original := createCommit("Original target")
	replacement := createCommit("Replacement target")
	commit := createCommit("Package update")

	snapshot := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: commit,
	}

	// Create the original preparation.
	_, err := repository.CreatePreparedRef(ctx, snapshot, original)
	if err != nil {
		t.Fatalf("create preparation: %v", err)
	}

	// Simulate a replacement during inspection.
	_, err = repository.DiscardPreparation(ctx, snapshot.Name)
	if err != nil {
		t.Fatalf("discard preparation: %v", err)
	}

	_, err = repository.CreatePreparedRef(ctx, snapshot, replacement)
	if err != nil {
		t.Fatalf("replace preparation: %v", err)
	}

	// Validate against the previously inspected target.
	err = builder.ValidatePublication(
		ctx,
		snapshot,
		distribution.UpdateAvailable,
		original,
		original,
	)

	if err == nil {
		t.Fatal("expected changed preparation rejection")
	}

	const want = "preparation changed during inspection"

	if err.Error() != want {
		t.Fatalf("expected %q, got %q", want, err)
	}

	// Ensure validation preserved the replacement.
	actual, err := repository.PreparedTarget(ctx, snapshot)
	if err != nil {
		t.Fatalf("read replacement preparation: %v", err)
	}

	if actual != replacement {
		t.Fatalf("expected target %s, got %s", replacement, actual)
	}
}

func TestValidatePublicationPreservesValidPreparation(t *testing.T) {
	ctx := context.Background()

	repository, directory := newTestRepository(t)
	builder := NewPackageBuilder(repository)

	// Create the original distribution revision.
	testutil.StageFile(t, repository, directory, "core.txt", "Version 1")
	testutil.CreateCommit(t, repository, "Initial version")

	target, err := repository.ResolveCommit(ctx, "HEAD")
	if err != nil {
		t.Fatal(err)
	}

	// Create the package update.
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

	// Create a valid local preparation.
	_, err = repository.CreatePreparedRef(ctx, snapshot, target)
	if err != nil {
		t.Fatalf("create preparation: %v", err)
	}

	// Repeated validation must preserve the preparation.
	for attempt := 1; attempt <= 2; attempt++ {
		err = builder.ValidatePublication(
			ctx,
			snapshot,
			distribution.UpdateAvailable,
			target,
			target,
		)
		if err != nil {
			t.Fatalf("validation attempt %d: %v", attempt, err)
		}
	}

	// Verify that the preparation remains readable and unchanged.
	actual, err := repository.PreparedTarget(ctx, snapshot)
	if err != nil {
		t.Fatalf("read preparation: %v", err)
	}

	if actual != target {
		t.Fatalf("expected target %s, got %s", target, actual)
	}
}
