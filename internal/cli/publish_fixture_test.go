package cli

import (
	"bytes"
	"context"
	"testing"
)

// publicationFixture provides an isolated package that has
// already been prepared and inspected for publication.
type publicationFixture struct {
	*statusFixture

	cmd *packageCommand

	stdout bytes.Buffer
	stderr bytes.Buffer

	original string
	prepared string
}

// newPublicationFixture creates an isolated distribution,
// prepares an eligible update and completes its inspection.
//
// Tests using this fixture must not run in parallel because
// publication environment isolation modifies process variables.
func newPublicationFixture(t *testing.T) *publicationFixture {
	t.Helper()

	isolatePublicationEnvironment(t)

	ctx := context.Background()

	f := &publicationFixture{
		statusFixture: newStatusFixture(t),
	}

	// Create the original distribution.
	f.commitPackage("Version 1", "Initial version")

	f.original = f.extractPackage()
	f.createDistribution(f.original)

	// Create an eligible update.
	f.commitPackage("Version 2", "Update core")
	f.writeConfiguration()

	code, _, diagnostics := runCLI(
		f.directory,
		"prepare",
		"core",
	)

	if code != exitSuccess {
		t.Fatalf("prepare package: %s", diagnostics)
	}

	f.cmd = newPackageCommand(
		display{},
		f.directory,
		"core",
		&f.stdout,
		&f.stderr,
		options{
			publish: true,
			yes:     true,
		},
	)

	// Complete inspection before the test introduces changes.
	if code := f.cmd.loadPackage(ctx); code != exitSuccess {
		t.Fatal("unable to load package")
	}

	if code := f.cmd.extractPackage(ctx); code != exitSuccess {
		t.Fatal("unable to extract package")
	}

	if code := f.cmd.checkPreparation(ctx); code != exitSuccess {
		t.Fatal("unable to verify preparation")
	}

	if code := f.cmd.inspectPackage(ctx); code != exitSuccess {
		t.Fatal("unable to inspect package")
	}

	f.prepared = f.cmd.snapshot.Commit

	f.stdout.Reset()
	f.stderr.Reset()

	return f
}

// assertPreparationPreserved verifies that both the prepared
// commit and its original target remain available for recovery.
func (f *publicationFixture) assertPreparationPreserved() {
	f.t.Helper()

	ctx := context.Background()

	commit, err := f.repository.ResolveCommit(
		ctx,
		"refs/nomadrelay/prepared/core",
	)
	if err != nil {
		f.t.Fatalf("resolve prepared reference: %v", err)
	}

	if commit != f.prepared {
		f.t.Fatal("publication modified the prepared commit")
	}

	target, err := f.repository.PreparedTarget(
		ctx,
		f.cmd.snapshot,
	)
	if err != nil {
		f.t.Fatalf("read preparation metadata: %v", err)
	}

	if target != f.original {
		f.t.Fatal("publication modified the prepared target")
	}
}

// assertRemoteUnchanged verifies that the distribution branch
// still points to its original commit.
func (f *publicationFixture) assertRemoteUnchanged() {
	f.t.Helper()

	remote, err := f.repository.Run(
		context.Background(),
		"--git-dir=../distribution.git",
		"rev-parse",
		"refs/heads/main",
	)
	if err != nil {
		f.t.Fatalf("read remote branch: %v", err)
	}

	if remote != f.original {
		f.t.Fatal("publication modified the remote distribution")
	}
}
