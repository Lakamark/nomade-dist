package workflow

import (
	"context"
	"errors"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
	"github.com/Lakamark/nomade-dist/internal/testutil"
)

func TestExtractReusesCachedCommit(t *testing.T) {
	ctx := context.Background()

	repository, directory := newTestRepository(t)
	builder := NewPackageBuilder(repository)

	const prefix = "packages/core"

	testutil.StageFile(
		t,
		repository,
		directory,
		"packages/core/core.txt",
		"Version 1",
	)

	testutil.CreateCommit(t, repository, "Initial core package")

	// The first extraction must populate the cache.
	first, cached, err := builder.Extract(ctx, "HEAD", prefix)
	if err != nil {
		t.Fatalf("first extraction: %v", err)
	}

	if first == "" {
		t.Fatal("expected an extracted commit")
	}

	if cached {
		t.Fatal("unexpected cache hit on first extraction")
	}

	// The second extraction must reuse the validated cache.
	second, cached, err := builder.Extract(ctx, "HEAD", prefix)
	if err != nil {
		t.Fatalf("second extraction: %v", err)
	}

	if !cached {
		t.Fatal("expected a cache hit on second extraction")
	}

	if second != first {
		t.Fatalf("expected commit %s, got %s", first, second)
	}
}

func TestExtractRejectsEmptyPrefix(t *testing.T) {
	t.Parallel()

	repository := git.NewRepository(t.TempDir())
	builder := NewPackageBuilder(repository)

	commit, cached, err := builder.Extract(
		context.Background(),
		"HEAD",
		"",
	)

	if !errors.Is(err, git.ErrEmptyPrefix) {
		t.Fatalf("expected ErrEmptyPrefix, got %v", err)
	}

	if commit != "" {
		t.Fatalf("unexpected commit: %s", commit)
	}

	if cached {
		t.Fatal("unexpected cache hit")
	}
}

func TestExtractPreservesCancellation(t *testing.T) {
	repository, _ := newTestRepository(t)
	builder := NewPackageBuilder(repository)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	commit, cached, err := builder.Extract(
		ctx,
		"HEAD",
		"packages/core",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if commit != "" {
		t.Fatalf("unexpected commit: %s", commit)
	}

	if cached {
		t.Fatal("unexpected cache hit")
	}
}
