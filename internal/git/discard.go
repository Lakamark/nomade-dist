package git

import (
	"context"
	"fmt"
)

// DiscardPreparation removes a complete local preparation pair
// and returns the discarded commit.
//
// The source and destination may have changed since preparation.
func (r *Repository) DiscardPreparation(
	ctx context.Context,
	name string,
) (string, error) {
	references, err := r.readPreparationRefs(ctx, name)
	if err != nil {
		return "", err
	}

	_, err = r.readPreparationMetadata(
		ctx,
		name,
		references.blob,
	)
	if err != nil {
		return "", err
	}

	preparedRef := PreparedNamespace + name
	metadataRef := PreparationMetadataNamespace + name

	// Both original object IDs must still match under Git's locks.
	transaction := fmt.Sprintf(
		"delete %s %s\ndelete %s %s\n",
		preparedRef,
		references.commit,
		metadataRef,
		references.blob,
	)

	_, err = r.runWithInput(
		ctx,
		preparationEnvironment(),
		transaction,
		"update-ref",
		"--no-deref",
		"--stdin",
	)
	if err != nil {
		return "", fmt.Errorf(
			"delete preparation for %q: %w",
			name,
			err,
		)
	}

	return references.commit, nil
}
