package git

import (
	"context"
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

var preparationName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// preparedMetadata validates the versioned preparation metadata
// format for SHA-1 and SHA-256 object IDs.
var preparedMetadata = regexp.MustCompile(
	`^v1 [0-9a-f]{64} ([0-9a-f]{40}|[0-9a-f]{64})$`,
)

const preparedNamespace = "refs/nomadrelay/prepared/"
const metadataNamespace = "refs/nomadrelay/preparation-meta/"

// Preparation binds the extracted revision to the exact configured destination.
type Preparation struct {
	Name   string
	Prefix string
	Remote string
	Branch string
	Commit string
}

func (p Preparation) fingerprint() string {
	fields := []string{p.Name, p.Prefix, p.Remote, p.Branch, p.Commit}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(fields, "\x00"))))
}

// CreatePreparedRef creates both refs or neither. Only resolved IDs and
// validated names may enter the line-oriented update-ref transaction.
func (r *Repository) CreatePreparedRef(ctx context.Context, p Preparation, target string) (string, error) {
	if !preparationName.MatchString(p.Name) {
		return "", fmt.Errorf("invalid preparation name %q", p.Name)
	}
	for _, id := range []string{p.Commit, target} {
		resolved, err := r.ResolveCommit(ctx, id)
		if err != nil {
			return "", err
		}
		if resolved != id {
			return "", fmt.Errorf("expected a full commit ID for %s", p.Name)
		}
	}

	data := "v1 " + p.fingerprint() + " " + target
	blob, err := r.runWithInput(ctx, nil, data, "hash-object", "-w", "--stdin")
	if err != nil {
		return "", err
	}
	ref := preparedNamespace + p.Name
	transaction := fmt.Sprintf("create %s %s\ncreate %s %s\n", ref, p.Commit, metadataNamespace+p.Name, blob)
	_, err = r.runWithInput(ctx, nil, transaction, "update-ref", "--no-deref", "--stdin")
	if err != nil {
		return "", fmt.Errorf("create %s: %w", ref, err)
	}

	return ref, nil
}

// PreparedTarget checks the local snapshot before any remote access.
func (r *Repository) PreparedTarget(ctx context.Context, p Preparation) (string, error) {
	if !preparationName.MatchString(p.Name) {
		return "", fmt.Errorf("invalid preparation name %q", p.Name)
	}

	ref := preparedNamespace + p.Name

	id, err := r.Run(ctx, "show-ref", "--verify", "--hash", ref)
	if err != nil {
		return "", fmt.Errorf("read preparation %s: %w", ref, err)
	}

	if id != p.Commit {
		return "", fmt.Errorf("prepared commit differs from the current extraction")
	}

	blob, err := r.Run(ctx, "show-ref", "--verify", "--hash", metadataNamespace+p.Name)
	if err != nil {
		return "", fmt.Errorf("locate preparation metadata: %w", err)
	}

	data, err := r.Run(ctx, "cat-file", "blob", blob)
	if err != nil {
		return "", fmt.Errorf("read preparation metadata: %w", err)
	}

	if !preparedMetadata.MatchString(data) {
		return "", fmt.Errorf("invalid preparation metadata for %q", p.Name)
	}

	fields := strings.Fields(data)

	if fields[1] != p.fingerprint() {
		return "", fmt.Errorf("invalid metadata or changed package configuration")
	}

	return fields[2], nil
}
