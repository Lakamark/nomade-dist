package git

import "testing"

// TestPreparationNamespacesPreserveCompatibility ensures that
// existing preparations remain accessible across versions.
func TestPreparationNamespacesPreserveCompatibility(t *testing.T) {
	t.Parallel()

	const prepared = "refs/nomadrelay/prepared/"
	const metadata = "refs/nomadrelay/preparation-meta/"

	if PreparedNamespace != prepared {
		t.Errorf(
			"unexpected prepared namespace: got %q, want %q",
			PreparedNamespace,
			prepared,
		)
	}

	if PreparationMetadataNamespace != metadata {
		t.Errorf(
			"unexpected metadata namespace: got %q, want %q",
			PreparationMetadataNamespace,
			metadata,
		)
	}
}
