package git

import (
	"context"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

const (
	// PreparedNamespace stores prepared distribution commits.
	PreparedNamespace = "refs/nomadrelay/prepared/"

	// PreparationMetadataNamespace stores the metadata associated
	// with prepared distribution commits.
	PreparationMetadataNamespace = "refs/nomadrelay/preparation-meta/"
)

var preparationName = regexp.MustCompile(
	`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`,
)

// preparedMetadata validates the versioned preparation metadata
// format for SHA-1 and SHA-256 object IDs.
var preparedMetadata = regexp.MustCompile(
	`^v1 [0-9a-f]{64} ([0-9a-f]{40}|[0-9a-f]{64})$`,
)

// Preparation binds the extracted revision to the exact
// configured destination.
type Preparation struct {
	Name   string
	Prefix string
	Remote string
	Branch string
	Commit string
}

func (p Preparation) fingerprint() string {
	fields := []string{
		p.Name,
		p.Prefix,
		p.Remote,
		p.Branch,
		p.Commit,
	}

	data := strings.Join(fields, "\x00")
	digest := sha256.Sum256([]byte(data))

	return fmt.Sprintf("%x", digest)
}

// CreatePreparedRef creates both preparation references atomically.
// Only validated names and resolved commit IDs enter the transaction.
func (r *Repository) CreatePreparedRef(
	ctx context.Context,
	preparation Preparation,
	target string,
) (string, error) {
	if !preparationName.MatchString(preparation.Name) {
		return "", fmt.Errorf(
			"invalid preparation name %q",
			preparation.Name,
		)
	}

	for _, id := range []string{preparation.Commit, target} {
		resolved, err := r.ResolveCommit(ctx, id)
		if err != nil {
			return "", err
		}

		if resolved != id {
			return "", fmt.Errorf(
				"expected a full commit ID for %s",
				preparation.Name,
			)
		}
	}

	metadata := "v1 " + preparation.fingerprint() + " " + target

	blob, err := r.runWithInput(
		ctx,
		nil,
		metadata,
		"hash-object",
		"-w",
		"--stdin",
	)
	if err != nil {
		return "", err
	}

	preparedRef := PreparedNamespace + preparation.Name
	metadataRef := PreparationMetadataNamespace + preparation.Name

	transaction := fmt.Sprintf(
		"create %s %s\ncreate %s %s\n",
		preparedRef,
		preparation.Commit,
		metadataRef,
		blob,
	)

	_, err = r.runWithInput(
		ctx,
		nil,
		transaction,
		"update-ref",
		"--no-deref",
		"--stdin",
	)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		existingTarget, readErr := r.PreparedTarget(ctx, preparation)

		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		if readErr == nil && existingTarget == target {
			return "", ErrAlreadyPrepared
		}

		return "", fmt.Errorf("create %s: %w", preparedRef, err)
	}

	return preparedRef, nil
}

// PreparedTarget checks the local snapshot before any remote access.
func (r *Repository) PreparedTarget(
	ctx context.Context,
	preparation Preparation,
) (string, error) {
	references, err := r.readPreparationRefs(ctx, preparation.Name)
	if err != nil {
		return "", fmt.Errorf("read preparation: %w", err)
	}

	if references.commit != preparation.Commit {
		return "", fmt.Errorf(
			"prepared commit differs from the current extraction",
		)
	}

	metadata, err := r.readPreparationMetadata(
		ctx,
		preparation.Name,
		references.blob,
	)
	if err != nil {
		return "", err
	}

	fields := strings.Fields(metadata)

	if fields[1] != preparation.fingerprint() {
		return "", fmt.Errorf(
			"invalid metadata or changed package configuration",
		)
	}

	return fields[2], nil
}
