package git

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// FetchBranch fetches a remote branch and returns its commit identifier.
func (r *Repository) FetchBranch(
	ctx context.Context,
	remote string,
	branch string,
) (commit string, err error) {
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
			err = errors.Join(err, cleanupErr)
		}
	}()

	_, err = r.Run(
		ctx,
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
