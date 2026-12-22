package cli

import "testing"

// TestPackageCount verifies singular and plural package labels.
func TestPackageCount(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		count    int
		expected string
	}{
		{"zero", 0, "0 packages"},
		{"singular", 1, "1 package"},
		{"plural", 2, "2 packages"},
		{"multiple", 10, "10 packages"},
		{"large inventory", 101, "101 packages"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := packageCount(tt.count)

			if got != tt.expected {
				t.Errorf(
					"packageCount(%d) = %q, want %q",
					tt.count,
					got,
					tt.expected,
				)
			}
		})
	}
}
