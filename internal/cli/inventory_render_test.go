package cli

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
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

// TestRichInventoryDisplaysUppercaseHeaders verifies that
// interactive inventory tables use uppercase column headings.
func TestRichInventoryDisplaysUppercaseHeaders(t *testing.T) {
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

	headers := []string{
		"PACKAGE",
		"SOURCE",
		"BRANCH",
		"PREPARED",
	}

	for _, header := range headers {
		if !strings.Contains(out.String(), header) {
			t.Errorf("missing inventory header %q in %q",
				header, out.String())
		}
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

// TestRichInventoryDisplaysRoundedBorders verifies that
// interactive inventory tables use rounded outer corners.
func TestRichInventoryDisplaysRoundedBorders(t *testing.T) {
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

	corners := []string{"╭", "╮", "╰", "╯"}

	for _, corner := range corners {
		if !strings.Contains(output, corner) {
			t.Errorf(
				"missing rounded border corner %q in %q",
				corner,
				output,
			)
		}
	}
}

// TestRichInventoryUsesBorderColor verifies that the inventory
// table uses the shared palette for its rounded borders.
func TestRichInventoryUsesBorderColor(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: true,
	}

	var out strings.Builder

	if err := ui.writeInventory(&out, options{}, nil); err != nil {
		t.Fatalf("write inventory: %v", err)
	}

	output := out.String()

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(terminalui.BorderColor))

	corners := []string{"╭", "╮", "╰", "╯"}

	for _, corner := range corners {
		expected := style.Render(corner)

		if !strings.Contains(output, expected) {
			t.Errorf(
				"expected colored border corner %q in %q",
				expected,
				output,
			)
		}
	}
}

// TestRichInventoryUsesHeadingColor verifies that inventory
// column headings use the shared heading color.
func TestRichInventoryUsesHeadingColor(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: true,
	}

	var out strings.Builder

	if err := ui.writeInventory(&out, options{}, nil); err != nil {
		t.Fatalf("write inventory: %v", err)
	}

	output := out.String()

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(terminalui.HeadingColor))

	headers := []string{
		"PACKAGE",
		"SOURCE",
		"BRANCH",
		"PREPARED",
	}

	for _, header := range headers {
		expected := style.Render(header)

		if !strings.Contains(output, expected) {
			t.Errorf(
				"expected colored inventory header %q in %q",
				expected,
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
