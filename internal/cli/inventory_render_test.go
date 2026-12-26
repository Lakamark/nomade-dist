package cli

import (
	"strings"
	"testing"
)

// TestRichInventoryDisplaysBrandedTitleWithoutColor verifies
// that the interactive inventory heading includes the application
// name without ANSI escape sequences when colors are disabled.
func TestRichInventoryDisplaysBrandedTitleWithoutColor(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	var out strings.Builder

	if err := ui.writeInventory(&out, options{}, nil); err != nil {
		t.Fatalf("write inventory: %v", err)
	}

	output := out.String()
	expected := "NomadeDist  ›  Package inventory"

	if !strings.Contains(output, expected) {
		t.Errorf("expected branded heading %q in %q",
			expected, output)
	}

	if strings.Contains(output, "\x1b") {
		t.Errorf("unexpected ANSI escape sequence in %q", output)
	}
}

// TestRichInventoryAlignsTableWithHeading verifies that
// inventory headers and package rows share the heading indentation.
func TestRichInventoryAlignsTableWithHeading(t *testing.T) {
	t.Parallel()

	ui := display{rich: true}

	rows := []item{
		{
			Package: "core",
			Source:  "packages/core",
			Branch:  "main",
			State:   "no",
		},
	}

	var out strings.Builder

	if err := ui.writeInventory(&out, options{}, rows); err != nil {
		t.Fatalf("write inventory: %v", err)
	}

	output := out.String()

	expectedPrefixes := []string{
		"\n  NomadeDist",
		"\n  ╭",
		"\n  │ PACKAGE",
		"\n  │ core",
		"\n  ╰",
	}

	for _, prefix := range expectedPrefixes {
		if !strings.Contains(output, prefix) {
			t.Errorf(
				"expected aligned prefix %q in %q",
				prefix,
				output,
			)
		}
	}
}

// TestRichInventoryDisplaysPreparationIndicators verifies
// that preparation states use readable labels and distinct
// symbols even when terminal colors are disabled.
func TestRichInventoryDisplaysPreparationIndicators(t *testing.T) {
	t.Parallel()

	tests := []struct {
		state    string
		expected string
	}{
		{"yes", "● Yes"},
		{"no", "○ No"},
		{"incomplete", "◐ Incomplete"},
	}

	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			t.Parallel()

			ui := display{
				rich:  true,
				color: false,
			}

			rows := []item{
				{
					Package: "core",
					Source:  "packages/core",
					Branch:  "main",
					State:   tt.state,
				},
			}

			var out strings.Builder

			if err := ui.writeInventory(&out, options{}, rows); err != nil {
				t.Fatalf("write inventory: %v", err)
			}

			if !strings.Contains(out.String(), tt.expected) {
				t.Errorf(
					"expected preparation indicator %q in %q",
					tt.expected,
					out.String(),
				)
			}
		})
	}
}
