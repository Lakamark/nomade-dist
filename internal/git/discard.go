package git

import (
	"context"
	"fmt"
	"regexp"
	"strings"
)

var preparedMetadata = regexp.MustCompile(`^v1 [0-9a-f]{64} ([0-9a-f]{40}|[0-9a-f]{64})$`)

// DiscardPreparation removes only a complete local pair and returns the
// discarded commit. The source and destination may have changed since prepare.
func (r *Repository) DiscardPreparation(ctx context.Context, name string) (string, error) {
	if !preparationName.MatchString(name) {
		return "", fmt.Errorf("invalid preparation name %q", name)
	}

	ref, meta := preparedNamespace+name, metadataNamespace+name
	env := []string{"GIT_NO_LAZY_FETCH=1", "GIT_NO_REPLACE_OBJECTS=1"}
	output, err := r.runWithEnvironment(ctx, env, "for-each-ref",
		"--format=%(refname) %(objectname) %(objecttype) %(symref)", ref, meta)
	if err != nil {
		return "", err
	}

	var commit, blob string
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 || (fields[0] != ref && fields[0] != meta) {
			continue
		}
		// Symbolic references have an additional field and must be left alone.
		if len(fields) != 3 {
			return "", fmt.Errorf("invalid or symbolic reference %s", fields[0])
		}
		switch {
		case fields[0] == ref && fields[2] == "commit":
			commit = fields[1]
		case fields[0] == meta && fields[2] == "blob":
			blob = fields[1]
		default:
			return "", fmt.Errorf("unexpected object type for %s", fields[0])
		}
	}
	if commit == "" && blob == "" {
		return "", fmt.Errorf("no local preparation for %q", name)
	}
	if commit == "" || blob == "" {
		return "", fmt.Errorf("incomplete preparation for %q", name)
	}

	data, err := r.runWithEnvironment(ctx, env, "cat-file", "blob", blob)
	if err != nil {
		return "", err
	}
	if !preparedMetadata.MatchString(data) {
		return "", fmt.Errorf("invalid preparation metadata for %q", name)
	}

	// Both old values are checked under Git's locks before either deletion.
	input := fmt.Sprintf("delete %s %s\ndelete %s %s\n", ref, commit, meta, blob)
	if _, err := r.runWithInput(ctx, env, input, "update-ref", "--no-deref", "--stdin"); err != nil {
		return "", fmt.Errorf("delete preparation for %q: %w", name, err)
	}

	return commit, nil
}
