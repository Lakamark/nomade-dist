package workflow

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestPublishRejectsChangedRemoteBeforePush(t *testing.T) {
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

	err := builder.Publish(
		context.Background(),
		snapshot,
		distribution.UpdateAvailable,
		target,
		expected,
	)

	if err == nil {
		t.Fatal("expected publication rejection")
	}

	const want = "remote branch changed since preparation"

	if err.Error() != want {
		t.Fatalf("expected %q, got %q", want, err)
	}
}

func TestPublishUpdatesRemoteAndCleansPreparation(t *testing.T) {
	fixture := newPublicationFixture(t)

	err := fixture.builder.Publish(
		context.Background(),
		fixture.snapshot,
		distribution.UpdateAvailable,
		fixture.target,
		fixture.target,
	)
	if err != nil {
		t.Fatalf("publish package: %v", err)
	}

	// Verify the published revision.
	actual := fixture.remoteHead(t)

	if actual != fixture.snapshot.Commit {
		t.Fatalf(
			"expected remote commit %s, got %s",
			fixture.snapshot.Commit,
			actual,
		)
	}

	// Verify that both references were removed.
	if refs := fixture.preparationRefs(t); refs != "" {
		t.Fatalf("unexpected remaining references: %q", refs)
	}

	// Verify that publication preserved the source revision.
	head := fixture.runGit(t, "rev-parse", "HEAD")

	if head != fixture.snapshot.Commit {
		t.Fatalf("source HEAD changed: %s", head)
	}
}

func TestPublishPreservesPreparationAfterConcurrentUpdate(t *testing.T) {
	fixture := newPublicationFixture(t)

	ctx := context.Background()

	// Capture both preparation references before publication.
	before := fixture.preparationRefs(t)

	if before == "" {
		t.Fatal("expected local preparation references")
	}

	// Simulate another writer updating the distribution
	// after the original inspection.
	concurrent := fixture.createCommit(t, "Concurrent update")

	fixture.runGit(
		t,
		"push",
		fixture.snapshot.Remote,
		"HEAD:refs/heads/main",
	)

	// Restore the original source revision.
	fixture.runGit(t, "reset", "--hard", fixture.snapshot.Commit)

	// Publish using the previously inspected target.
	err := fixture.builder.Publish(
		ctx,
		fixture.snapshot,
		distribution.UpdateAvailable,
		fixture.target,
		fixture.target,
	)

	if err == nil {
		t.Fatal("expected concurrent publication rejection")
	}

	if !errors.Is(err, git.ErrPublishUncertain) {
		t.Fatalf("expected publication error, got %v", err)
	}

	// The concurrent update must remain untouched.
	actual := fixture.remoteHead(t)

	if actual != concurrent {
		t.Fatalf(
			"expected remote commit %s, got %s",
			concurrent,
			actual,
		)
	}

	// Both preparation references must remain unchanged.
	after := fixture.preparationRefs(t)

	if after != before {
		t.Fatal("publication changed preparation references")
	}

	// The original preparation must remain readable.
	target, err := fixture.repository.PreparedTarget(
		ctx,
		fixture.snapshot,
	)
	if err != nil {
		t.Fatalf("read preparation: %v", err)
	}

	if target != fixture.target {
		t.Fatalf("unexpected preparation target: %s", target)
	}
}
