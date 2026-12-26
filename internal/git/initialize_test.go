package git

import (
	"context"
	"errors"
	"testing"
)

// TestInitializeDistributionRejectsLateReferences simulates a competing
// writer between the initial inspection and the user's confirmation.
func TestInitializeDistributionRejectsLateReferences(t *testing.T) {
	t.Parallel()

	for _, ref := range []string{"refs/heads/main", "refs/heads/other", "refs/tags/v1"} {
		t.Run(ref, func(t *testing.T) {
			t.Parallel()

			ctx := context.Background()
			local := newTestRepository(t)
			remote := newTestRepository(t)
			createTestCommit(t, local, "Package")
			id, err := local.Head(ctx)
			if err != nil {
				t.Fatal(err)
			}
			p := Preparation{Name: "core", Remote: remote.directory, Branch: "main", Commit: id}
			if empty, err := local.IsRemoteEmpty(ctx, p.Remote); err != nil || !empty {
				t.Fatalf("expected empty destination: %v", err)
			}
			createTestCommit(t, remote, "Concurrent commit")
			other, err := remote.Head(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if ref != "refs/heads/main" {
				if _, err := remote.Run(ctx, "update-ref", ref, other); err != nil {
					t.Fatal(err)
				}
				if _, err := remote.Run(ctx, "update-ref", "-d", "refs/heads/main"); err != nil {
					t.Fatal(err)
				}
			}
			if err := local.InitializeDistribution(ctx, p); !errors.Is(err, ErrRemoteNotEmpty) {
				t.Fatalf("expected non-empty destination error, got %v", err)
			}
			refs, err := local.Run(ctx, "ls-remote", "--refs", "--", p.Remote)
			if err != nil || refs != other+"\t"+ref {
				t.Fatalf("unexpected references: %q, %v", refs, err)
			}
		})
	}
}

// TestInitialLeaseRejectsConcurrentFastForward exercises the lease itself.
// An ordinary push would advance the branch created by another publisher.
func TestInitialLeaseRejectsConcurrentFastForward(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	local := newTestRepository(t)
	remote := newTestRepository(t)
	createTestCommit(t, local, "First")
	base, err := local.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := local.Run(ctx, "push", remote.directory, base+":refs/heads/release"); err != nil {
		t.Fatal(err)
	}
	createTestCommit(t, local, "Second")
	tip, err := local.Head(ctx)
	if err != nil {
		t.Fatal(err)
	}
	env, err := local.buildFetchEnvironment(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// A matching tip produces a successful Git exit without creating a ref.
	err = local.pushWithLease(ctx, env, remote.directory, "release", base, "")
	if !errors.Is(err, ErrPublishUncertain) {
		t.Fatalf("existing identical tip reported as created: %v", err)
	}
	err = local.pushWithLease(ctx, env, remote.directory, "release", tip, "")
	if !errors.Is(err, ErrPublishUncertain) {
		t.Fatalf("expected rejected create-only push, got %v", err)
	}
	if got, err := local.FetchBranch(ctx, remote.directory, "release"); err != nil || got != base {
		t.Fatalf("concurrent branch changed: %q, %v", got, err)
	}
}
