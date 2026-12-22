package git

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestReadPreparationRefsPreservesCancellation(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	references, err := repository.readPreparationRefs(
		ctx,
		"logger",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if references != (preparationRefs{}) {
		t.Fatalf("expected empty references, got %+v", references)
	}
}

func TestReadPreparationRefsIgnoresDescendantReferences(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	stageTestFile(t, repository, "logger.txt", "Version 1")
	createTestCommit(t, repository, "Initial version")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve repository HEAD: %v", err)
	}

	// Create a descendant outside the exact preparation pair.
	descendant := PreparedNamespace + "logger/archive"

	_, err = repository.Run(
		ctx,
		"update-ref",
		descendant,
		commit,
	)
	if err != nil {
		t.Fatalf("create descendant reference: %v", err)
	}

	before := snapshotReferences(t, repository)

	references, err := repository.readPreparationRefs(
		ctx,
		"logger",
	)

	if err == nil {
		t.Fatal("expected missing preparation error")
	}

	if !strings.Contains(err.Error(), "no local preparation") {
		t.Fatalf("unexpected preparation error: %v", err)
	}

	if references != (preparationRefs{}) {
		t.Fatalf("expected empty references, got %+v", references)
	}

	assertReferencesUnchanged(t, repository, before)
}

func TestReadPreparationMetadataPreservesGitErrors(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	// A missing object must produce a Git command error.
	missingObject := strings.Repeat("0", 40)

	metadata, err := repository.readPreparationMetadata(
		ctx,
		"logger",
		missingObject,
	)

	if err == nil {
		t.Fatal("expected metadata read failure")
	}

	var commandErr *CommandError

	if !errors.As(err, &commandErr) {
		t.Fatalf("expected CommandError, got %T: %v", err, err)
	}

	if commandErr.Command != "cat-file" {
		t.Fatalf(
			"expected cat-file command error, got %q",
			commandErr.Command,
		)
	}

	if metadata != "" {
		t.Fatalf("expected empty metadata, got %q", metadata)
	}
}
