package cli

import (
	"context"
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

// TestRichStatusAllDisplaysBrandedTable verifies that interactive
// package inspection uses the shared branded table presentation.
func TestRichStatusAllDisplaysBrandedTable(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	opts := options{
		all: true,
	}

	rows := []item{
		{
			Package: "core",
			Branch:  "main",
			Status:  "up to date",
		},
		{
			Package: "toolkit",
			Branch:  "main",
			Status:  "update available",
		},
	}

	var out strings.Builder

	if err := ui.writeInventory(&out, opts, rows); err != nil {
		t.Fatalf("render distribution status: %v", err)
	}

	output := out.String()

	expected := []string{
		"NomadeDist  ›  Distribution status",
		"PACKAGE",
		"BRANCH",
		"STATUS",
		"DETAILS",
		"core",
		"toolkit",
		"main",
		"up to date",
		"update available",
		"│",
	}

	for _, fragment := range expected {
		if !strings.Contains(output, fragment) {
			t.Errorf(
				"missing %q in distribution status:\n%s",
				fragment,
				output,
			)
		}
	}

	if strings.Contains(output, "\x1b[") {
		t.Error("unexpected ANSI colors in uncolored output")
	}
}

// TestRichStatusAllPreservesPartialFailures verifies that
// failed inspections remain visible alongside successful
// package results in the interactive status table.
func TestRichStatusAllPreservesPartialFailures(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	rows := []item{
		{
			Package: "core",
			Branch:  "main",
			Status:  "up to date",
		},
		{
			Package: "toolkit",
			Branch:  "main",
			Status:  "failed",
			Error:   "unable to fetch the remote branch",
		},
	}

	var out strings.Builder

	err := ui.writeInventory(
		&out,
		options{all: true},
		rows,
	)
	if err != nil {
		t.Fatalf("render partial results: %v", err)
	}

	output := out.String()

	expected := []string{
		"core",
		"toolkit",
		"up to date",
		"failed",
		"unable to fetch the remote branch",
	}

	for _, fragment := range expected {
		if !strings.Contains(output, fragment) {
			t.Errorf(
				"missing %q in partial results:\n%s",
				fragment,
				output,
			)
		}
	}
}

// inventoryStatusCase defines the expected visual representation
// of a distribution status in the interactive inventory table.
type inventoryStatusCase struct {
	name       string
	status     string
	detail     string
	label      string
	foreground string
}

// inventoryStatusCases returns the supported distribution
// states and their expected semantic presentation.
func inventoryStatusCases() []inventoryStatusCase {
	return []inventoryStatusCase{
		{
			name:       "up to date",
			status:     "up to date",
			label:      "✓ up to date",
			foreground: terminalui.SuccessColor,
		},
		{
			name:       "update available",
			status:     "update available",
			label:      "↑ update available",
			foreground: terminalui.HeadingColor,
		},
		{
			name:       "distribution ahead",
			status:     "distribution ahead",
			label:      "↓ distribution ahead",
			foreground: terminalui.WarningColor,
		},
		{
			name:       "diverged histories",
			status:     "diverged histories",
			label:      "↔ diverged histories",
			foreground: terminalui.WarningColor,
		},
		{
			name:       "unrelated histories",
			status:     "unrelated histories",
			label:      "! unrelated histories",
			foreground: terminalui.ErrorColor,
		},
		{
			name:       "inspection failed",
			status:     "failed",
			detail:     "unable to fetch the remote branch",
			label:      "✗ failed",
			foreground: terminalui.ErrorColor,
		},
		{
			name:       "unknown status",
			status:     "unknown",
			label:      "? unknown",
			foreground: terminalui.MutedColor,
		},
	}
}

// TestRichStatusAllDisplaysStatusIndicators verifies that
// interactive distribution reports preserve semantic symbols
// when terminal colors are disabled.
func TestRichStatusAllDisplaysStatusIndicators(t *testing.T) {
	t.Parallel()

	for _, tt := range inventoryStatusCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ui := display{
				rich:  true,
				color: false,
			}

			rows := []item{
				{
					Package: "core",
					Branch:  "main",
					Status:  tt.status,
					Error:   tt.detail,
				},
			}

			var out strings.Builder

			err := ui.writeInventory(
				&out,
				options{all: true},
				rows,
			)
			if err != nil {
				t.Fatalf("render distribution status: %v", err)
			}

			output := out.String()

			if !strings.Contains(output, tt.label) {
				t.Errorf(
					"missing status indicator %q in:\n%s",
					tt.label,
					output,
				)
			}

			if strings.Contains(output, "\x1b[") {
				t.Error("unexpected ANSI escape sequence")
			}
		})
	}
}

// TestRichStatusAllUsesSemanticColors verifies that each
// distribution state uses the expected shared foreground
// color and status indicator.
func TestRichStatusAllUsesSemanticColors(t *testing.T) {
	t.Parallel()

	for _, tt := range inventoryStatusCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ui := display{
				rich:  true,
				color: true,
			}

			rows := []item{
				{
					Package: "core",
					Branch:  "main",
					Status:  tt.status,
					Error:   tt.detail,
				},
			}

			var out strings.Builder

			err := ui.writeInventory(
				&out,
				options{all: true},
				rows,
			)
			if err != nil {
				t.Fatalf("render distribution status: %v", err)
			}

			expected := lipgloss.NewStyle().
				Foreground(lipgloss.Color(tt.foreground)).
				Render(tt.label)

			if !strings.Contains(out.String(), expected) {
				t.Errorf(
					"missing semantic status color\nwant: %q\ngot:  %q",
					expected,
					out.String(),
				)
			}
		})
	}
}

// TestRichStatusAllAvoidsDuplicateDiagnostics verifies that
// interactive inspection failures are displayed in the status
// table without redundant diagnostics or misleading completion
// messages above the report.
func TestRichStatusAllAvoidsDuplicateDiagnostics(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial package")
	f.createDistribution(f.extractPackage())

	writeConfigurationFile(t, f.directory, `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../distribution.git",
				"branch": "main"
			},
			"toolkit": {
				"prefix": "packages/core",
				"remote": "../missing.git",
				"branch": "main"
			}
		}
	}`)

	ui := display{
		rich:  true,
		color: false,
	}

	var out strings.Builder
	var diag strings.Builder

	code := ui.inventory(
		context.Background(),
		f.directory,
		&out,
		&diag,
		options{all: true},
	)

	if code != exitFailure {
		t.Fatalf("expected partial failure, got %d", code)
	}

	output := out.String()
	feedback := diag.String()

	if !strings.Contains(output, "core") {
		t.Error("missing successful package")
	}

	if !strings.Contains(output, "toolkit") {
		t.Error("missing failed package")
	}

	if !strings.Contains(output, "✗ failed") {
		t.Error("missing failure indicator")
	}

	if !strings.Contains(
		output,
		"unable to fetch the remote branch",
	) {
		t.Errorf("missing inspection diagnostic: %q", output)
	}

	if strings.Contains(feedback, "Inventory complete") {
		t.Error("unexpected inventory completion message")
	}

	if strings.Contains(
		feedback,
		"unable to fetch the remote branch",
	) {
		t.Error("duplicated inspection diagnostic")
	}
}

// TestRichStatusAllExplainsUninitializedDistribution verifies
// that an empty remote is presented as an informational state
// without reporting an inspection failure.
func TestRichStatusAllExplainsUninitializedDistribution(
	t *testing.T,
) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	rows := []item{
		{
			Package: "core",
			Branch:  "main",
			Status:  "up to date",
		},
		{
			Package: "toolkit",
			Branch:  "main",
			Status:  "not initialized",
		},
	}

	var output strings.Builder

	err := ui.renderRichDistributionStatus(&output, rows)
	if err != nil {
		t.Fatalf("unexpected rendering error: %v", err)
	}

	got := output.String()

	for _, expected := range []string{
		"✓ up to date",
		"○ not initialized",
		"Remote repository is empty",
	} {
		if !strings.Contains(got, expected) {
			t.Errorf(
				"missing expected content %q:\n%s",
				expected,
				got,
			)
		}
	}

	for _, unexpected := range []string{
		"✗ failed",
		"? unknown",
		"unable to fetch",
	} {
		if strings.Contains(got, unexpected) {
			t.Errorf(
				"unexpected content %q:\n%s",
				unexpected,
				got,
			)
		}
	}

	if strings.Count(got, "Remote repository is empty") != 1 {
		t.Error("expected exactly one empty repository explanation")
	}

	if rows[1].Error != "" {
		t.Error("an empty repository must not become an inspection error")
	}
}

func TestDistributionStatusDetails(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		row  item
		want string
	}{
		{
			name: "up to date",
			row:  item{Status: "up to date"},
			want: "",
		},
		{
			name: "update available",
			row:  item{Status: "update available"},
			want: "",
		},
		{
			name: "distribution ahead",
			row:  item{Status: "distribution ahead"},
			want: "",
		},
		{
			name: "diverged histories",
			row:  item{Status: "diverged histories"},
			want: "",
		},
		{
			name: "unrelated histories",
			row:  item{Status: "unrelated histories"},
			want: "",
		},
		{
			name: "not initialized",
			row:  item{Status: "not initialized"},
			want: "Remote repository is empty",
		},
		{
			name: "inspection failure",
			row: item{
				Status: "failed",
				Error:  "unable to fetch the remote branch",
			},
			want: "unable to fetch the remote branch",
		},
		{
			name: "error takes precedence over empty repository",
			row: item{
				Status: "not initialized",
				Error:  "remote inspection interrupted",
			},
			want: "remote inspection interrupted",
		},
		{
			name: "error without status",
			row: item{
				Error: "inspection failed",
			},
			want: "inspection failed",
		},
		{
			name: "unknown status",
			row:  item{Status: "unknown"},
			want: "",
		},
		{
			name: "unsupported status",
			row:  item{Status: "unexpected status"},
			want: "",
		},
		{
			name: "empty item",
			row:  item{},
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := distributionStatusDetails(tt.row)

			if got != tt.want {
				t.Errorf(
					"expected details %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}

func TestDistributionStatusDetailsSanitizesTerminalControls(
	t *testing.T,
) {
	t.Parallel()

	row := item{
		Status: "failed",
		Error:  "\x1b[31mremote failure\x1b[0m",
	}

	got := distributionStatusDetails(row)

	if strings.Contains(got, "\x1b") {
		t.Errorf("unexpected terminal escape sequence: %q", got)
	}

	if !strings.Contains(got, "remote failure") {
		t.Errorf("expected readable error details, got %q", got)
	}
}
