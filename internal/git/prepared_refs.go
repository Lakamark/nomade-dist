package git

import (
	"context"
	"fmt"
	"strings"
)

// preparationRefs contains the object IDs of a complete
// preparation reference pair.
type preparationRefs struct {
	commit string
	blob   string
}

// preparationEnvironment prevents lazy fetching and object
// replacement while inspecting local preparation objects.
func preparationEnvironment() []string {
	return []string{
		"GIT_NO_LAZY_FETCH=1",
		"GIT_NO_REPLACE_OBJECTS=1",
	}
}

// readPreparationRefs reads both preparation references and
// rejects incomplete pairs, symbolic references and invalid types.
func (r *Repository) readPreparationRefs(
	ctx context.Context,
	name string,
) (preparationRefs, error) {
	if !preparationName.MatchString(name) {
		return preparationRefs{}, fmt.Errorf(
			"invalid preparation name %q",
			name,
		)
	}

	preparedRef := PreparedNamespace + name
	metadataRef := PreparationMetadataNamespace + name

	output, err := r.runWithEnvironment(
		ctx,
		preparationEnvironment(),
		"for-each-ref",
		"--format=%(refname) %(objectname) %(objecttype) %(symref)",
		preparedRef,
		metadataRef,
	)
	if err != nil {
		return preparationRefs{}, err
	}

	var references preparationRefs

	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)

		if len(fields) == 0 {
			continue
		}

		ref := fields[0]

		// Git may also return references below the requested names.
		if ref != preparedRef && ref != metadataRef {
			continue
		}

		// Symbolic references contain an additional target field.
		if len(fields) != 3 {
			return preparationRefs{}, fmt.Errorf(
				"invalid or symbolic reference %s",
				ref,
			)
		}

		objectID := fields[1]
		objectType := fields[2]

		switch {
		case ref == preparedRef && objectType == "commit":
			references.commit = objectID

		case ref == metadataRef && objectType == "blob":
			references.blob = objectID

		default:
			return preparationRefs{}, fmt.Errorf(
				"unexpected object type for %s",
				ref,
			)
		}
	}

	if references.commit == "" && references.blob == "" {
		return preparationRefs{}, fmt.Errorf(
			"no local preparation for %q",
			name,
		)
	}

	if references.commit == "" || references.blob == "" {
		return preparationRefs{}, fmt.Errorf(
			"incomplete preparation for %q",
			name,
		)
	}

	return references, nil
}

// readPreparationMetadata reads and validates the metadata format
// without requiring access to the package configuration.
func (r *Repository) readPreparationMetadata(
	ctx context.Context,
	name string,
	blob string,
) (string, error) {
	metadata, err := r.runWithEnvironment(
		ctx,
		preparationEnvironment(),
		"cat-file",
		"blob",
		blob,
	)
	if err != nil {
		return "", fmt.Errorf("read preparation metadata: %w", err)
	}

	if !preparedMetadata.MatchString(metadata) {
		return "", fmt.Errorf(
			"invalid preparation metadata for %q",
			name,
		)
	}

	return metadata, nil
}
