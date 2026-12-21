package workflow

import (
	"context"
	"errors"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/distribution"
)

func TestInspectDetectsAvailableUpdate(t *testing.T) {
	fixture := newPublicationFixture(t)

	ctx := context.Background()

	before := fixture.preparationRefs(t)

	status, target, err := fixture.builder.Inspect(
		ctx,
		fixture.snapshot,
	)
	if err != nil {
		t.Fatalf("inspect package: %v", err)
	}

	if status != distribution.UpdateAvailable {
		t.Fatalf("expected update available, got %s", status)
	}

	if target != fixture.target {
		t.Fatalf(
			"expected target %s, got %s",
			fixture.target,
			target,
		)
	}

	// Inspection must preserve local preparations.
	after := fixture.preparationRefs(t)

	if after != before {
		t.Fatal("inspection modified preparation references")
	}

	// Inspection must preserve the remote branch.
	remote := fixture.remoteHead(t)

	if remote != fixture.target {
		t.Fatalf("unexpected remote revision: %s", remote)
	}
}

func TestInspectDetectsUpToDatePackage(t *testing.T) {
	fixture := newPublicationFixture(t)

	ctx := context.Background()

	// Inspect the revision already present on the remote.
	snapshot := fixture.snapshot
	snapshot.Commit = fixture.target

	status, target, err := fixture.builder.Inspect(ctx, snapshot)
	if err != nil {
		t.Fatalf("inspect package: %v", err)
	}

	if status != distribution.UpToDate {
		t.Fatalf("expected up to date, got %s", status)
	}

	if target != fixture.target {
		t.Fatalf("expected target %s, got %s", fixture.target, target)
	}
}

func TestInspectPreservesCancellation(t *testing.T) {
	fixture := newPublicationFixture(t)

	before := fixture.preparationRefs(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	status, target, err := fixture.builder.Inspect(
		ctx,
		fixture.snapshot,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}

	if status != distribution.Unknown {
		t.Fatalf("expected unknown status, got %s", status)
	}

	if target != "" {
		t.Fatalf("unexpected target: %s", target)
	}

	// Cancellation must preserve local preparations.
	after := fixture.preparationRefs(t)

	if after != before {
		t.Fatal("cancellation modified preparation references")
	}
}
