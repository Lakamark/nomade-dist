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
	if err := validateRemote(p.Remote); err != nil {
		return err
	}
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

	// Require a literal destination. An alias or rewritten URL could point
	// the push somewhere other than the destination reviewed by the user.
	url, err := r.Run(ctx, "ls-remote", "--get-url", "--", p.Remote)
	if err != nil {
		return err
	}
	if url != p.Remote || (!strings.ContainsAny(url, "/\\:") && url != ".") {
		return fmt.Errorf("publish requires a literal URL or explicit repository path")
	}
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
		input := fmt.Sprintf("%s %s %s\n%s %s %s\n", action, preparedNamespace+p.Name, p.Commit,
			action, metadataNamespace+p.Name, blob)
		_, err := r.runWithInput(ctx, env, input, "update-ref", "--no-deref", "--stdin")
		return err
	}

	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	alias := "nomadrelay-" + hex.EncodeToString(nonce[:])
	key := "remote." + alias
	ref := "refs/heads/" + p.Branch
	if err := pair("verify"); err != nil {
		return fmt.Errorf("preparation changed before push: %w", err)
	}
	// The explicit push URL disables pushInsteadOf. The lease is an exact
	// compare-and-swap, in addition to the ancestry check above.
	_, err = r.runWithEnvironment(ctx, env,
		"-c", key+".url="+url, "-c", key+".pushurl="+url,
		"push", "--porcelain", "--no-follow-tags", "--recurse-submodules=no",
		"--force-with-lease="+ref+":"+expected, "--", alias, p.Commit+":"+ref)
	if err != nil {
		return fmt.Errorf("push failed or interrupted, verify remote before retrying: %w", err)
	}

	actual, err := r.FetchBranch(ctx, p.Remote, p.Branch)
	if err != nil {
		return fmt.Errorf("push completed, remote verification failed: %w", err)
	}
	if actual != p.Commit {
		return fmt.Errorf("push completed but remote tip differs, preparation retained")
	}
	if err := pair("delete"); err != nil {
		return fmt.Errorf("published and verified but local cleanup failed: %w", err)
	}
	return nil
}
