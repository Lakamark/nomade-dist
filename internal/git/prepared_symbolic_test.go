package git

import (
	"context"
	"strings"
	"testing"
)

// newSymbolicPreparationFixture creates an isolated repository
// containing a valid preparation and its metadata.
func newSymbolicPreparationFixture(t *testing.T) (*Repository, Preparation) {
	t.Helper()

	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	stageTestFile(t, repository, "logger.txt", "Version 1")
	createTestCommit(t, repository, "Initial version")

	commit, err := repository.Head(ctx)
	if err != nil {
		t.Fatalf("resolve repository HEAD: %v", err)
	}

	preparation := Preparation{
		Name:   "logger",
		Prefix: "packages/logger",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: commit,
	}

	_, err = repository.CreatePreparedRef(
		ctx,
		preparation,
		commit,
	)
	if err != nil {
		t.Fatalf("create preparation: %v", err)
	}

	return repository, preparation
}

// assertSymbolicReferenceRejected verifies that the failure
// identifies the expected symbolic reference.
func assertSymbolicReferenceRejected(
	t *testing.T,
	err error,
	ref string,
) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected symbolic reference rejection for %s", ref)
	}

	expected := "invalid or symbolic reference " + ref

	if !strings.Contains(err.Error(), expected) {
		t.Fatalf("expected %q, got %v", expected, err)
	}
}

// snapshotReferences captures direct and symbolic Git references.
func snapshotReferences(t *testing.T, repository *Repository) string {
	t.Helper()

	references, err := repository.Run(
		context.Background(),
		"for-each-ref",
		"--format=%(refname) %(objectname) %(symref)",
	)
	if err != nil {
		t.Fatalf("snapshot repository references: %v", err)
	}

	return references
}

// assertReferencesUnchanged verifies that a rejected operation
// preserved all references captured before the operation.
func assertReferencesUnchanged(
	t *testing.T,
	repository *Repository,
	before string,
) {
	t.Helper()

	after := snapshotReferences(t, repository)

	if after != before {
		t.Fatalf(
			"repository references changed\nbefore:\n%s\nafter:\n%s",
			before,
			after,
		)
	}
}

func TestPreparedTargetRejectsSymbolicReference(t *testing.T) {
	repository, preparation := newSymbolicPreparationFixture(t)
	ctx := context.Background()

	preparedRef := PreparedNamespace + preparation.Name

	// Resolve the current branch without assuming its name.
	branchRef, err := repository.Run(
		ctx,
		"symbolic-ref",
		"HEAD",
	)
	if err != nil {
		t.Fatalf("resolve current branch: %v", err)
	}

	// Replace the direct preparation reference with a symbolic one.
	_, err = repository.Run(
		ctx,
		"symbolic-ref",
		preparedRef,
		branchRef,
	)
	if err != nil {
		t.Fatalf("create symbolic preparation reference: %v", err)
	}

	before := snapshotReferences(t, repository)

	// Reading a symbolic preparation must fail.
	_, err = repository.PreparedTarget(ctx, preparation)

	assertSymbolicReferenceRejected(t, err, preparedRef)
	assertReferencesUnchanged(t, repository, before)
}

func TestPreparedTargetRejectsSymbolicMetadataReference(t *testing.T) {
	repository, preparation := newSymbolicPreparationFixture(t)
	ctx := context.Background()

	metadataRef := PreparationMetadataNamespace + preparation.Name

	// Read the original metadata object.
	metadataID, err := repository.Run(
		ctx,
		"show-ref",
		"--verify",
		"--hash",
		metadataRef,
	)
	if err != nil {
		t.Fatalf("read metadata reference: %v", err)
	}

	// Preserve the metadata in a separate test reference.
	const alternateRef = "refs/test/logger-metadata"

	_, err = repository.Run(
		ctx,
		"update-ref",
		alternateRef,
		metadataID,
	)
	if err != nil {
		t.Fatalf("create alternate metadata reference: %v", err)
	}

	// Replace the direct metadata reference with a symbolic one.
	_, err = repository.Run(
		ctx,
		"symbolic-ref",
		metadataRef,
		alternateRef,
	)
	if err != nil {
		t.Fatalf("create symbolic metadata reference: %v", err)
	}

	before := snapshotReferences(t, repository)

	// Reading symbolic metadata must fail.
	_, err = repository.PreparedTarget(ctx, preparation)

	assertSymbolicReferenceRejected(t, err, metadataRef)
	assertReferencesUnchanged(t, repository, before)
}
