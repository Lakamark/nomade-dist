package git

import (
	"context"
	"errors"
	"fmt"
	"os"
)

// ErrRemoteNotEmpty indicates that a destination advertised a reference
// before the initial branch could be created.
var ErrRemoteNotEmpty = errors.New("initialization requires an empty remote repository")

// InitializeDistribution creates only the configured branch at a pinned
// commit. Recheck advertised references after consent, then require the
// target branch to be absent at push time. The lease protects that branch
// only. Git cannot atomically assert the absence of every other reference.
func (r *Repository) InitializeDistribution(ctx context.Context, p Preparation) error {
	if err := r.validateBranchName(ctx, p.Branch); err != nil {
		return err
	}
	if err := r.CheckPublishDestination(ctx, p.Remote); err != nil {
		return err
	}
	if !preparationName.MatchString(p.Name) || p.Commit == "" {
		return errors.New("invalid initialization snapshot")
	}
	shallow, err := r.IsShallow(ctx)
	if err != nil {
		return err
	}
	if shallow {
		return ErrShallowRepository
	}
	env, err := r.buildFetchEnvironment(ctx)
	if err != nil {
		return err
	}
	env = append(env, "GIT_NO_REPLACE_OBJECTS=1", "GIT_GRAFT_FILE="+os.DevNull)
	id, err := r.runWithEnvironment(ctx, env,
		"rev-parse", "--verify", "--end-of-options", p.Commit+"^{commit}")
	if err != nil {
		return err
	}
	if id != p.Commit {
		return errors.New("initialization requires a full commit ID")
	}

	empty, err := r.IsRemoteEmpty(ctx, p.Remote)
	if err != nil {
		return err
	}
	if !empty {
		return ErrRemoteNotEmpty
	}
	if err := r.pushWithLease(ctx, env, p.Remote, p.Branch, id, ""); err != nil {
		return err
	}

	actual, err := r.FetchBranch(ctx, p.Remote, p.Branch)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPublishVerificationFailed, err)
	}
	if actual != id {
		return ErrPublishVerificationFailed
	}
	return nil
}
