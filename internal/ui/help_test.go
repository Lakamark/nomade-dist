package ui

import (
	"testing"

	"charm.land/lipgloss/v2"
)

// TestRenderHelpEntriesWithoutColor verifies that help entries
// align their descriptions using the longest label without
// introducing terminal escape sequences or table borders.
func TestRenderHelpEntriesWithoutColor(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "list",
			Description: "List configured packages",
		},
		{
			Label:       "status",
			Description: "Inspect package distribution status",
		},
		{
			Label:       "publish",
			Description: "Publish a prepared update",
		},
	}

	want := "  list     List configured packages\n" +
		"  status   Inspect package distribution status\n" +
		"  publish  Publish a prepared update"

	got := RenderHelpEntries(entries, false)

	if got != want {
		t.Fatalf("unexpected help entries:\nwant:\n%s\ngot:\n%s", want, got)
	}
}

// TestRenderHelpEntriesWithColor verifies that labels use
// the NomadeDist brand color while descriptions and column
// spacing remain unchanged.
func TestRenderHelpEntriesWithColor(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "list",
			Description: "List configured packages",
		},
		{
			Label:       "publish",
			Description: "Publish a prepared update",
		},
	}

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrandColor))

	want := "  " + style.Render("list") + "     List configured packages\n" +
		"  " + style.Render("publish") + "  Publish a prepared update"

	got := RenderHelpEntries(entries, true)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpEntriesEmpty verifies that empty input
// produces no output, spacing or terminal escape sequences.
func TestRenderHelpEntriesEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []HelpEntry
		color   bool
	}{
		{
			name: "nil entries",
		},
		{
			name:    "empty entries",
			entries: []HelpEntry{},
		},
		{
			name:  "nil entries with color",
			color: true,
		},
		{
			name:    "empty entries with color",
			entries: []HelpEntry{},
			color:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpEntries(tt.entries, tt.color)

			if got != "" {
				t.Fatalf("expected empty output, got %q", got)
			}
		})
	}
}

// TestRenderHelpEntriesUnicode verifies that column alignment
// uses visible terminal cell widths instead of UTF-8 byte lengths.
func TestRenderHelpEntriesUnicode(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "list",
			Description: "ASCII label",
		},
		{
			Label:       "café",
			Description: "Accented label",
		},
		{
			Label:       "日本",
			Description: "Wide characters",
		},
		{
			Label:       "publish",
			Description: "Longest label",
		},
	}

	want := "  list     ASCII label\n" +
		"  café     Accented label\n" +
		"  日本     Wide characters\n" +
		"  publish  Longest label"

	got := RenderHelpEntries(entries, false)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpEntriesSingleEntry verifies that a single
// entry preserves indentation and minimum column spacing
// without introducing a trailing newline.
func TestRenderHelpEntriesSingleEntry(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "doctor",
			Description: "Check the local environment",
		},
	}

	const want = "  doctor  Check the local environment"

	got := RenderHelpEntries(entries, false)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpSectionWithoutColor verifies that a help section
// renders its title followed by aligned entries without terminal
// escape sequences or a trailing newline.
func TestRenderHelpSectionWithoutColor(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "doctor",
			Description: "Check the local environment",
		},
		{
			Label:       "list",
			Description: "List configured packages",
		},
		{
			Label:       "status",
			Description: "Inspect package distribution status",
		},
	}

	want := "Available commands:\n" +
		"  doctor  Check the local environment\n" +
		"  list    List configured packages\n" +
		"  status  Inspect package distribution status"

	got := RenderHelpSection("Available commands", entries, false)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpSectionWithColor verifies that section headings
// and entry labels use the NomadeDist visual identity without
// applying operational status colors to help content.
func TestRenderHelpSectionWithColor(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "doctor",
			Description: "Check the local environment",
		},
		{
			Label:       "status",
			Description: "Inspect package distribution status",
		},
	}

	headingStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(HeadingColor))

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrandColor))

	want := headingStyle.Render("Available commands:") + "\n" +
		"  " + labelStyle.Render("doctor") + "  Check the local environment\n" +
		"  " + labelStyle.Render("status") + "  Inspect package distribution status"

	got := RenderHelpSection("Available commands", entries, true)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpSectionEmpty verifies that sections without
// entries produce no heading, spacing or escape sequences.
func TestRenderHelpSectionEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []HelpEntry
		color   bool
	}{
		{
			name: "nil entries",
		},
		{
			name:    "empty entries",
			entries: []HelpEntry{},
		},
		{
			name:  "nil entries with color",
			color: true,
		},
		{
			name:    "empty entries with color",
			entries: []HelpEntry{},
			color:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpSection(
				"Available commands",
				tt.entries,
				tt.color,
			)

			if got != "" {
				t.Fatalf("expected empty output, got %q", got)
			}
		})
	}
}

// TestRenderHelpSectionSingleEntry verifies that a section
// containing one entry preserves the expected heading,
// indentation and column spacing.
func TestRenderHelpSectionSingleEntry(t *testing.T) {
	t.Parallel()

	entries := []HelpEntry{
		{
			Label:       "--version",
			Description: "Display the application version",
		},
	}

	const want = "Options:\n" +
		"  --version  Display the application version"

	got := RenderHelpSection("Options", entries, false)

	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// TestRenderHelpHeader verifies that the application name
// and build version preserve their respective visual styles.
func TestRenderHelpHeader(t *testing.T) {
	t.Parallel()

	const version = "v0.1.0-alpha.4"

	brandStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrandColor))

	versionStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color(MutedColor))

	tests := []struct {
		name  string
		color bool
		want  string
	}{
		{
			name: "without color",
			want: "NomadeDist " + version,
		},
		{
			name:  "with color",
			color: true,
			want: brandStyle.Render("NomadeDist") + " " +
				versionStyle.Render(version),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpHeader(version, tt.color)

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

// TestRenderHelpExample verifies command highlighting,
// argument preservation and spacing for example commands.
func TestRenderHelpExample(t *testing.T) {
	t.Parallel()

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(BrandColor))

	tests := []struct {
		name      string
		command   string
		arguments string
		color     bool
		want      string
	}{
		{
			name:    "without arguments",
			command: "list",
			want:    "  nomade-dist list",
		},
		{
			name:      "with arguments",
			command:   "status",
			arguments: "--all",
			want:      "  nomade-dist status --all",
		},
		{
			name:    "colored command without arguments",
			command: "list",
			color:   true,
			want:    "  nomade-dist " + style.Render("list"),
		},
		{
			name:      "colored command with arguments",
			command:   "init",
			arguments: "logger --dry-run",
			color:     true,
			want: "  nomade-dist " + style.Render("init") +
				" logger --dry-run",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpExample(
				tt.command,
				tt.arguments,
				tt.color,
			)

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

// TestRenderHelpFooter verifies that secondary guidance uses
// the muted foreground color when enabled and preserves the
// original message without additional whitespace.
func TestRenderHelpFooter(t *testing.T) {
	t.Parallel()

	const message = `Run "nomade-dist <command> --help" for more information.`

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(MutedColor))

	tests := []struct {
		name  string
		color bool
		want  string
	}{
		{
			name: "without color",
			want: message,
		},
		{
			name:  "with muted color",
			color: true,
			want:  style.Render(message),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpFooter(message, tt.color)

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

// TestRenderHelpSectionsSharedWidth verifies that independent
// sections share the widest visible label across all entries.
//
// Empty sections must not introduce additional headings or
// blank lines, and Unicode labels must use terminal cell widths.
func TestRenderHelpSectionsSharedWidth(t *testing.T) {
	t.Parallel()

	sections := []HelpSection{
		{
			Title: "Inspection",
			Entries: []HelpEntry{
				{
					Label:       "list",
					Description: "List packages",
				},
				{
					Label:       "日本",
					Description: "Wide characters",
				},
			},
		},
		{
			Title: "Empty section",
		},
		{
			Title: "Distribution",
			Entries: []HelpEntry{
				{
					Label:       "synchronize",
					Description: "Synchronize packages",
				},
				{
					Label:       "café",
					Description: "Accented characters",
				},
			},
		},
	}

	const want = "Inspection:\n" +
		"  list         List packages\n" +
		"  日本         Wide characters\n" +
		"\n" +
		"Distribution:\n" +
		"  synchronize  Synchronize packages\n" +
		"  café         Accented characters"

	got := RenderHelpSections(sections, false)

	if got != want {
		t.Fatalf(
			"unexpected shared section alignment:\nwant:\n%s\ngot:\n%s",
			want,
			got,
		)
	}
}

// TestRenderHelpWarning verifies that warning sections preserve
// indentation and apply the warning color exclusively to the
// heading without modifying explanatory content.
func TestRenderHelpWarning(t *testing.T) {
	t.Parallel()

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color(WarningColor))

	tests := []struct {
		name  string
		lines []string
		color bool
		want  string
	}{
		{
			name: "nil lines",
		},
		{
			name:  "empty lines",
			lines: []string{},
		},
		{
			name:  "empty warning with color",
			color: true,
		},
		{
			name: "single line",
			lines: []string{
				"Verify the destination.",
			},
			want: "Warning:\n" +
				"  Verify the destination.",
		},
		{
			name: "multiple lines",
			lines: []string{
				"Verify the destination.",
				"Review the extracted history.",
			},
			want: "Warning:\n" +
				"  Verify the destination.\n" +
				"  Review the extracted history.",
		},
		{
			name: "colored warning heading",
			lines: []string{
				"Verify the destination.",
				"Review the extracted history.",
			},
			color: true,
			want: style.Render("Warning:") + "\n" +
				"  Verify the destination.\n" +
				"  Review the extracted history.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := RenderHelpWarning(tt.lines, tt.color)

			if got != tt.want {
				t.Fatalf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
