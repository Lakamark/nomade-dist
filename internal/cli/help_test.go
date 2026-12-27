package cli

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	terminalui "github.com/Lakamark/nomade-dist/internal/ui"
)

// TestRenderHelpPageHeader verifies that the help page identifies
// NomadeDist, displays the supplied build version and introduces
// the general command syntax.
func TestRenderHelpPageHeader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		version string
	}{
		{
			name:    "development build",
			version: "dev",
		},
		{
			name:    "prerelease build",
			version: "v0.1.0-alpha.4",
		},
		{
			name:    "stable build",
			version: "v1.0.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want := "NomadeDist " + tt.version + "\n\n" +
				"Distribute packages from a Git monorepo.\n\n" +
				"Usage:\n" +
				"  nomade-dist <command> [arguments] [options]"

			got := renderHelpPage(tt.version, false)

			if !strings.HasPrefix(got, want) {
				t.Fatalf(
					"expected help page to start with %q, got %q",
					want,
					got,
				)
			}
		})
	}
}

// TestRenderHelpPageColoredHeader verifies that the help page
// uses the NomadeDist brand palette while preserving the native
// terminal color for descriptions and command syntax.
func TestRenderHelpPageColoredHeader(t *testing.T) {
	t.Parallel()

	const version = "v0.1.0-alpha.4"

	brandStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(terminalui.BrandColor))

	versionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(terminalui.MutedColor))

	headingStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(terminalui.HeadingColor))

	want := brandStyle.Render("NomadeDist") + " " +
		versionStyle.Render(version) + "\n\n" +
		"Distribute packages from a Git monorepo.\n\n" +
		headingStyle.Render("Usage:") + "\n" +
		"  nomade-dist <command> [arguments] [options]"

	got := renderHelpPage(version, true)

	if !strings.HasPrefix(got, want) {
		t.Fatalf(
			"expected colored help header %q, got %q",
			want,
			got,
		)
	}
}

// TestRenderHelpPageGeneralOptions verifies that the general
// help page documents application-level options with consistent
// alignment and spacing.
func TestRenderHelpPageGeneralOptions(t *testing.T) {
	t.Parallel()

	const want = "\n\nOptions:\n" +
		"  -h, --help  Display help for a command\n" +
		"  --version   Display the application version"

	got := renderHelpPage("dev", false)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected general options section %q, got %q",
			want,
			got,
		)
	}
}

// TestRenderHelpPageOutputOptions verifies that command output
// options are documented separately from application-level
// options without introducing terminal escape sequences.
func TestRenderHelpPageOutputOptions(t *testing.T) {
	t.Parallel()

	const want = "\n\nOutput options:\n" +
		"  --plain     Use plain text output\n" +
		"  --json      Output results as JSON\n" +
		"  --pretty    Indent JSON output\n" +
		"  --no-color  Disable colored output\n" +
		"  --verbose   Display additional information"

	got := renderHelpPage("dev", false)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected output options section %q, got %q",
			want,
			got,
		)
	}
}

// TestRenderHelpPageInspectionCommands verifies that repository
// inspection commands are grouped under a dedicated section
// with consistent descriptions and column alignment.
func TestRenderHelpPageInspectionCommands(t *testing.T) {
	t.Parallel()

	const want = "\n\nInspection:\n" +
		"  doctor  Check the local environment\n" +
		"  list    List configured packages and preparations\n" +
		"  status  Inspect package distribution status"

	got := renderHelpPage("dev", false)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected inspection commands section %q, got %q",
			want,
			got,
		)
	}
}

// TestRenderHelpPageDistributionCommands verifies that package
// distribution commands are presented in workflow order with
// consistent descriptions and column alignment.
func TestRenderHelpPageDistributionCommands(t *testing.T) {
	t.Parallel()

	const want = "\n\nDistribution:\n" +
		"  init     Initialize an empty remote repository\n" +
		"  prepare  Prepare a package update locally\n" +
		"  publish  Publish a prepared update\n" +
		"  review   Create a branch for a pull request\n" +
		"  discard  Remove a local preparation"

	got := renderHelpPage("dev", false)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected distribution commands section %q, got %q",
			want,
			got,
		)
	}
}

// TestRenderHelpPageCommandCoverage verifies that every registered
// command is documented exactly once across the help command groups.
//
// It also rejects obsolete or unknown command entries.
func TestRenderHelpPageCommandCoverage(t *testing.T) {
	t.Parallel()

	groups := [][]terminalui.HelpEntry{
		inspectionHelpCommands(),
		distributionHelpCommands(),
	}

	documented := make(map[string]int)

	for _, group := range groups {
		for _, entry := range group {
			documented[entry.Label]++

			if _, exists := commandSyntax[entry.Label]; !exists {
				t.Errorf(
					"help documents unknown command %q",
					entry.Label,
				)
			}
		}
	}

	for command := range commandSyntax {
		count := documented[command]

		switch {
		case count == 0:
			t.Errorf(
				"registered command %q is missing from help",
				command,
			)

		case count > 1:
			t.Errorf(
				"command %q is documented %d times",
				command,
				count,
			)
		}
	}
}

// TestRenderHelpPageExamples verifies that the help page
// provides practical examples without demonstrating an
// immediate remote publication.
func TestRenderHelpPageExamples(t *testing.T) {
	t.Parallel()

	const want = "\n\nExamples:\n" +
		"  nomade-dist list\n" +
		"  nomade-dist status --all\n" +
		"  nomade-dist init logger --dry-run\n" +
		"  nomade-dist publish logger --dry-run"

	got := renderHelpPage("dev", false)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected examples section %q, got %q",
			want,
			got,
		)
	}
}

// TestRenderHelpPageFooter verifies that the help page ends
// with guidance for accessing command-specific documentation
// without introducing an additional trailing newline.
func TestRenderHelpPageFooter(t *testing.T) {
	t.Parallel()

	const want = "\n\nRun \"nomade-dist <command> --help\" for more information."

	got := renderHelpPage("dev", false)

	if !strings.HasSuffix(got, want) {
		t.Fatalf(
			"expected help footer %q, got %q",
			want,
			got,
		)
	}
}
