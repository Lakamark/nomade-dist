package git

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

// PublishPrepared pushes one immutable fast-forward and verifies the result
// before removing the exact prepared pair. It never retries an uncertain push.
func (r *Repository) PublishPrepared(ctx context.Context, p Preparation, expected string) error {
	if err := r.validateBranchName(ctx, p.Branch); err != nil {
		return err
	}
	if !preparationName.MatchString(p.Name) || p.Commit == expected {
		return fmt.Errorf("invalid publication snapshot")
	}
	env, err := r.buildFetchEnvironment(ctx)
	if err != nil {
		return err
	}
	env = append(env, "GIT_NO_REPLACE_OBJECTS=1", "GIT_GRAFT_FILE="+os.DevNull)

	if err := r.CheckPublishDestination(ctx, p.Remote); err != nil {
		return err
	}
	url := p.Remote
	for _, id := range []string{expected, p.Commit} {
		if resolved, err := r.ResolveCommit(ctx, id); err != nil {
			return err
		} else if resolved != id {
			return fmt.Errorf("publication requires full commit IDs")
		}
	}
	if _, err := r.runWithEnvironment(ctx, env, "merge-base", "--is-ancestor", expected, p.Commit); err != nil {
		return fmt.Errorf("cannot verify fast-forward: %w", err)
	}

	data := "v1 " + p.fingerprint() + " " + expected
	blob, err := r.runWithInput(ctx, env, data, "hash-object", "--stdin")
	if err != nil {
		return err
	}
	pair := func(action string) error {
		input := fmt.Sprintf("%s %s %s\n%s %s %s\n", action, PreparedNamespace+p.Name, p.Commit,
			action, PreparationMetadataNamespace+p.Name, blob)
		_, err := r.runWithInput(ctx, env, input, "update-ref", "--no-deref", "--stdin")
		return err
	}

	if err := pair("verify"); err != nil {
		return fmt.Errorf("preparation changed before push: %w", err)
	}

	if err := r.pushWithLease(ctx, env, url, p.Branch, p.Commit, expected); err != nil {
		return err
	}

	actual, err := r.FetchBranch(ctx, p.Remote, p.Branch)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrPublishVerificationFailed, err)
	}
	if actual != p.Commit {
		return fmt.Errorf("push completed but remote tip differs, preparation retained")
	}
	if err := pair("delete"); err != nil {
		return fmt.Errorf("%w: %w", ErrPublishCleanupFailed, err)
	}
	return nil
}

// CheckPublishDestination rejects aliases and fetch URL rewrites so the
// reviewed destination is the literal endpoint used for publication.
func (r *Repository) CheckPublishDestination(ctx context.Context, remote string) error {
	if err := validateRemote(remote); err != nil {
		return err
	}
	url, err := r.Run(ctx, "ls-remote", "--get-url", "--", remote)
	if err != nil {
		return err
	}
	if url != remote || (!strings.ContainsAny(url, "/\\:") && url != ".") {
		return fmt.Errorf("publish requires a literal URL or explicit repository path")
	}
	return nil
}

// pushWithLease creates a new branch when expected is empty. Callers
// updating an existing branch must first verify fast-forward ancestry.
func (r *Repository) pushWithLease(ctx context.Context, env []string, url, branch, commit, expected string) error {
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	alias := "nomadrelay-" + hex.EncodeToString(nonce[:])
	key := "remote." + alias
	ref := "refs/heads/" + branch
	// Limit the push independently of local preparation checks
	// and post-publication verification.
	timeout := r.pushTimeout
	if timeout <= 0 {
		timeout = defaultPushTimeout
	}

	pushCtx, cancelPush := context.WithTimeout(ctx, timeout)

	// The explicit push URL disables pushInsteadOf. The lease is an exact
	// compare-and-swap, in addition to the ancestry check above.
	output, err := r.runWithEnvironment(pushCtx, env,
		"-c", key+".url="+url, "-c", key+".pushurl="+url,
		"push", "--porcelain", "--no-follow-tags", "--recurse-submodules=no",
		"--force-with-lease="+ref+":"+expected, "--", alias, commit+":"+ref)

	cancelPush()

	if err != nil {
		return fmt.Errorf("%w: %w", ErrPublishUncertain, err)
	}
	// Git reports success for an identical tip even when a create-only
	// lease was requested. Require the porcelain flag for a new ref.
	if expected == "" {
		for _, line := range strings.Split(output, "\n") {
			if strings.HasPrefix(line, "*\t"+commit+":"+ref+"\t") {
				return nil
			}
		}
		return fmt.Errorf("%w: Git did not confirm branch creation", ErrPublishUncertain)
	}
	return nil
}
