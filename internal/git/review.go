package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

var (
	ErrReviewConflict = errors.New("remote content differs from the common ancestor")
	ErrReviewHistory  = errors.New("review requires one common ancestor and a new package tree")
	ErrReviewExists   = errors.New("review branch already exists")
	ErrReviewStale    = errors.New("distribution branch changed")
)

// ReviewPlan pins the two inspected parents. Its private fields prevent
// callers from substituting another destination after confirmation.
type ReviewPlan struct {
	source Preparation
	base   string
	tree   string
	merge  bool
}

// Branch identifies this source/base pair without exposing the remote URL.
func (p ReviewPlan) Branch() string {
	return fmt.Sprintf("distribution/%s-%.12s-%.12s", p.source.Name, p.source.Commit, p.base)
}

func (p ReviewPlan) NeedsMerge() bool { return p.merge }

// PlanReview allows a non-fast-forward only when the destination has
// exactly the same tree as the unique merge base. No files are merged.
func (r *Repository) PlanReview(ctx context.Context, p Preparation, base string) (ReviewPlan, error) {
	var empty ReviewPlan
	if !preparationName.MatchString(p.Name) {
		return empty, ErrReviewHistory
	}
	if err := r.validateBranchName(ctx, p.Branch); err != nil {
		return empty, err
	}
	if err := r.CheckPublishDestination(ctx, p.Remote); err != nil {
		return empty, err
	}
	shallow, err := r.IsShallow(ctx)
	if err != nil {
		return empty, err
	}
	if shallow {
		return empty, ErrShallowRepository
	}
	env := []string{"GIT_NO_REPLACE_OBJECTS=1", "GIT_GRAFT_FILE=" + os.DevNull}
	run := func(args ...string) (string, error) {
		return r.runWithEnvironment(ctx, env, args...)
	}
	for _, id := range []string{p.Commit, base} {
		resolved, err := run("rev-parse", "--verify", "--end-of-options", id+"^{commit}")
		if err != nil {
			return empty, err
		}
		if resolved != id {
			return empty, ErrReviewHistory
		}
	}
	ancestor, err := run("merge-base", "--all", base, p.Commit)
	if err != nil {
		if hasExitCode(ctx, err, 1) {
			return empty, ErrReviewHistory
		}
		return empty, err
	}
	if len(strings.Fields(ancestor)) != 1 || ancestor == p.Commit {
		return empty, ErrReviewHistory
	}
	trees, err := run("rev-parse", ancestor+"^{tree}", base+"^{tree}", p.Commit+"^{tree}")
	if err != nil {
		return empty, err
	}
	ids := strings.Fields(trees)
	if len(ids) != 3 || ids[1] == ids[2] {
		return empty, ErrReviewHistory
	}
	if ids[0] != ids[1] {
		return empty, ErrReviewConflict
	}
	plan := ReviewPlan{source: p, base: base, tree: ids[2], merge: ancestor != base}
	if strings.EqualFold(plan.Branch(), p.Branch) {
		return empty, ErrInvalidBranch
	}
	if err := r.validateBranchName(ctx, plan.Branch()); err != nil {
		return empty, err
	}
	env, err = r.buildFetchEnvironment(ctx)
	if err != nil {
		return empty, err
	}
	timeout := r.fetchTimeout
	if timeout <= 0 {
		timeout = defaultFetchTimeout
	}
	probe, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	// Reject even identical tips. Git may otherwise treat them as up to date.
	existing, err := r.runWithEnvironment(probe, env,
		"ls-remote", "--heads", "--", p.Remote, "refs/heads/"+plan.Branch())
	if err != nil {
		return empty, err
	}
	if existing != "" {
		return empty, ErrReviewExists
	}
	return plan, nil
}

// PushReview never updates the configured branch or touches preparation
// references. A merge commit preserves both histories and the source tree.
func (r *Repository) PushReview(ctx context.Context, plan ReviewPlan) (string, error) {
	p := plan.source
	current, err := r.PlanReview(ctx, p, plan.base)
	if err != nil {
		return "", err
	}
	if plan != current {
		return "", ErrReviewStale
	}
	env, err := r.buildFetchEnvironment(ctx)
	if err != nil {
		return "", err
	}
	env = append(env, "GIT_NO_REPLACE_OBJECTS=1", "GIT_GRAFT_FILE="+os.DevNull)
	tip := p.Commit
	if plan.merge {
		tip, err = r.runWithEnvironment(ctx, env, "commit-tree", plan.tree,
			"-p", plan.base, "-p", p.Commit, "-m", "Prepare "+p.Name+" for review")
		if err != nil {
			return "", err
		}
	}

	base, err := r.FetchBranch(ctx, p.Remote, p.Branch)
	if err != nil {
		return "", err
	}
	if base != plan.base {
		return "", ErrReviewStale
	}
	if err := r.pushWithLease(ctx, env, p.Remote, plan.Branch(), tip, ""); err != nil {
		return tip, err
	}
	actual, err := r.FetchBranch(ctx, p.Remote, plan.Branch())
	if err != nil {
		return tip, fmt.Errorf("%w: %w", ErrPublishVerificationFailed, err)
	}
	if actual != tip {
		return tip, ErrPublishVerificationFailed
	}
	base, err = r.FetchBranch(ctx, p.Remote, p.Branch)
	if err != nil {
		return tip, fmt.Errorf("%w: %w", ErrPublishVerificationFailed, err)
	}
	if base != plan.base {
		return tip, ErrReviewStale
	}
	return tip, nil
}
