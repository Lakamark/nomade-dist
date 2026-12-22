package git

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

// FetchBranch fetches a remote branch and returns its commit identifier.
func (r *Repository) FetchBranch(
	ctx context.Context,
	remote string,
	branch string,
) (commit string, err error) {
	if err := validateRemote(remote); err != nil {
		return "", err
	}

	if err := r.validateBranchName(ctx, branch); err != nil {
		return "", err
	}

	environment, err := r.buildFetchEnvironment(ctx)
	if err != nil {
		return "", err
	}

	var identifier [16]byte

	if _, err := rand.Read(identifier[:]); err != nil {
		return "", fmt.Errorf("generate temporary reference: %w", err)
	}

	reference := "refs/nomadrelay/fetch/" +
		hex.EncodeToString(identifier[:])

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(
			context.WithoutCancel(ctx),
			5*time.Second,
		)
		defer cancel()

		_, cleanupErr := r.Run(
			cleanupCtx,
			"update-ref",
			"--no-deref",
			"-d",
			reference,
		)

		if cleanupErr != nil {
			commit = ""
			err = errors.Join(err, &CleanupError{
				Err: cleanupErr,
			})
		}
	}()

	// Limit the fetch operation independently of local validation,
	// commit resolution and temporary reference cleanup.
	timeout := r.fetchTimeout
	if timeout <= 0 {
		timeout = defaultFetchTimeout
	}

	fetchCtx, cancelFetch := context.WithTimeout(ctx, timeout)
	defer cancelFetch()

	_, err = r.runWithEnvironment(
		fetchCtx,
		environment,
		"fetch",
		"--no-tags",
		"--no-recurse-submodules",
		"--no-write-fetch-head",
		"--refmap=",
		"--",
		remote,
		"refs/heads/"+branch+":"+reference,
	)
	if err != nil {
		return "", err
	}

	return r.ResolveCommit(ctx, reference)
}

// validateRemote rejects malformed remotes and unsupported URL schemes.
func validateRemote(remote string) error {
	trimmed := strings.TrimSpace(remote)

	if trimmed == "" {
		return ErrEmptyRemote
	}

	if trimmed != remote || strings.HasPrefix(remote, "-") {
		return ErrInvalidRemote
	}

	for i := 0; i < len(remote); i++ {
		if remote[i] < 0x20 || remote[i] == 0x7F {
			return ErrInvalidRemote
		}
	}

	matches := remoteSchemePattern.FindStringSubmatch(remote)

	if matches != nil && !supportsRemoteScheme(matches[1]) {
		return ErrUnsupportedRemoteProtocol
	}

	return nil
}

// validateBranchName validates a branch name using Git reference rules.
func (r *Repository) validateBranchName(
	ctx context.Context,
	branch string,
) error {
	if strings.TrimSpace(branch) == "" {
		return ErrEmptyBranch
	}

	if strings.IndexByte(branch, 0) >= 0 ||
		strings.HasPrefix(branch, "-") ||
		strings.HasPrefix(branch, "refs/") {
		return ErrInvalidBranch
	}

	_, err := r.Run(
		ctx,
		"check-ref-format",
		"refs/heads/"+branch,
	)
	if err == nil {
		return nil
	}

	if hasExitCode(ctx, err, 1) {
		return ErrInvalidBranch
	}

	return err
}
