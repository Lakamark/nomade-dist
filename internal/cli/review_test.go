package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestReviewSuccessiveProtectedMerges(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	base := f.extractPackage()
	f.createDistribution(base)
	f.writeConfiguration()

	git := func(args ...string) string {
		t.Helper()
		out, err := f.repository.Run(context.Background(), args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	remote := func(args ...string) string {
		t.Helper()
		return git(append([]string{"--git-dir=../distribution.git"}, args...)...)
	}
	git("config", "user.name", "Review Test")
	git("config", "user.email", "review@example.invalid")
	for i := 1; i <= 3; i++ {
		change := fmt.Sprintf("Update %d", i)
		f.commitPackage(change, change)
		local := f.extractPackage()
		head := git("rev-parse", "HEAD")
		refs := remote("show-ref")
		code, out, diag := runCLI(f.directory, "review", "core", "--dry-run", "--json")
		var plan struct {
			Branch string `json:"review_branch"`
			DryRun bool   `json:"dry_run"`
		}
		if code != 0 || json.Unmarshal([]byte(out), &plan) != nil || !plan.DryRun ||
			!strings.HasPrefix(plan.Branch, "distribution/core-") || remote("show-ref") != refs {
			t.Fatalf("cycle %d dry run: %d %q %q", i, code, out, diag)
		}
		code, out, diag = runCLI(f.directory, "review", "core", "--yes")
		if code != 0 || !strings.Contains(out, plan.Branch) {
			t.Fatalf("cycle %d push: %d %q %q", i, code, out, diag)
		}
		tip := remote("rev-parse", "refs/heads/"+plan.Branch)
		git("merge-base", "--is-ancestor", base, tip)
		git("merge-base", "--is-ancestor", local, tip)
		if git("rev-parse", tip+"^{tree}") != git("rev-parse", local+"^{tree}") ||
			remote("rev-parse", "main") != base || git("rev-parse", "HEAD") != head {
			t.Fatal("unexpected tree, base or checkout")
		}
		if i == 1 {
			if tip != local {
				t.Fatal("fast-forward should preserve extracted commit")
			}
		} else if git("show", "-s", "--format=%P", tip) != base+" "+local {
			t.Fatal("missing review parents")
		}

		if code, _, diag := runCLI(f.directory, "review", "core", "--yes"); code != 1 ||
			!strings.Contains(diag, "already exists") || remote("rev-parse", plan.Branch) != tip {
			t.Fatalf("existing review branch was not protected: %d %q", code, diag)
		}

		// Simulate the hosting service merging the PR without squashing.
		base = git("commit-tree", tip+"^{tree}", "-p", base, "-p", tip, "-m", "Merge review")
		git("push", "../distribution.git", base+":refs/heads/main")
	}
}

func TestReviewRejectsContentConflictAndMissingConsent(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	f.createDistribution(f.extractPackage())
	f.writeConfiguration()
	f.commitPackage("Local", "Local")
	f.commitDistribution("Remote", "Remote")

	for _, args := range [][]string{
		{"review", "core"},
		{"review", "core", "--dry-run", "--yes"},
		{"review", "core", "--all"},
	} {
		if code, _, _ := runCLI(f.directory, args...); code != 2 {
			t.Fatalf("expected usage failure for %v, got %d", args, code)
		}
	}
	for _, flag := range []string{"--dry-run", "--yes"} {
		code, out, diag := runCLI(f.directory, "review", "core", flag)
		if code != 1 || out != "" || !strings.Contains(diag, "remote content") {
			t.Fatalf("expected conflict: %d %q %q", code, out, diag)
		}
	}
}

func TestReviewRechecksBaseBeforePush(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	base := f.extractPackage()
	f.createDistribution(base)
	f.commitPackage("Next", "Next")
	p := git.Preparation{
		Name:   "core",
		Prefix: "packages/core",
		Remote: "../distribution.git",
		Branch: "main",
		Commit: f.extractPackage(),
	}
	ctx := context.Background()
	plan, err := f.repository.PlanReview(ctx, p, base)
	if err != nil {
		t.Fatal(err)
	}
	f.commitDistribution("Concurrent", "Advance remote")
	tip, err := f.repository.PushReview(ctx, plan)
	if tip != "" || !errors.Is(err, git.ErrReviewStale) {
		t.Fatalf("unexpected result after base moved: %q %v", tip, err)
	}
	refs, err := f.repository.Run(ctx, "--git-dir=../distribution.git",
		"for-each-ref", "refs/heads/distribution/")
	if err != nil || refs != "" {
		t.Fatalf("unexpected review refs: %q %v", refs, err)
	}
}
