package cli

import (
	"strings"
	"testing"
)

// TestCommandHelpPages checks the public entry point from an empty directory.
// Both aliases must work without a repository, configuration or consent.
func TestCommandHelpPages(t *testing.T) {
	t.Parallel()

	for command, syntax := range commandSyntax {
		t.Run(command, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			code, page, diag := runCLI(dir, command, "--help")

			if code != exitSuccess || diag != "" {
				t.Fatalf("unexpected help result: code=%d stderr=%q", code, diag)
			}

			code, short, diag := runCLI(dir, command, "-h")

			if code != exitSuccess || diag != "" || short != page {
				t.Fatal("-h and --help must produce identical successful output")
			}

			if strings.Contains(page, "\x1b") || strings.Contains(page, "\n\n\n") {
				t.Fatal("redirected help contains ANSI escapes or empty sections")
			}

			for _, fragment := range []string{
				"NomadeDist " + version + "\n",
				"Usage:\n  nomade-dist " + syntax + "\n",
				"Output options:\n",
				"Examples:\n",
				"Run \"nomade-dist --help\" for general information.\n",
			} {
				if strings.Count(page, fragment) != 1 {
					t.Errorf("expected exactly one occurrence of %q", fragment)
				}
			}

			push := command == "init" || command == "publish" || command == "review"
			checkHelpSection(t, page, "Arguments", command != "list" && command != "doctor")
			checkHelpSection(t, page, "Options", push || command == "status")
			checkHelpSection(t, page, "Warning", push || command == "discard")
		})
	}
}

// checkHelpSection detects missing, duplicate or irrelevant section headings.
func checkHelpSection(t *testing.T, page, title string, expected bool) {
	t.Helper()

	want := 0
	if expected {
		want = 1
	}

	if got := strings.Count(page, "\n\n"+title+":\n"); got != want {
		t.Errorf("expected %d %q sections, got %d", want, title, got)
	}
}

// TestCommandHelpGuidance covers the operational differences between commands.
// Examples are checked as text and never executed.
func TestCommandHelpGuidance(t *testing.T) {
	t.Parallel()

	tests := map[string][]string{
		"publish": {
			"Publish without interactive confirmation",
			"nomade-dist prepare logger\n",
			"nomade-dist publish logger --dry-run\n",
			"Publication updates the configured remote branch.",
		},
		"review": {
			"Preview the review branch without pushing",
			"Push the review branch without confirmation",
			"nomade-dist review logger --dry-run\n",
			"Open the pull request separately.",
		},
		"prepare": {
			"Save an eligible update locally without pushing.",
			"nomade-dist prepare logger\n",
			"nomade-dist publish logger --dry-run\n",
		},
		"discard": {
			"nomade-dist discard logger\n",
			"Discard removes the local preparation immediately.",
			"The remote branch is unchanged.",
		},
		"status": {
			"Use a package name or --all, never both",
			"Inspect all configured packages",
			"nomade-dist status logger\n",
			"nomade-dist status --all --json --pretty\n",
		},
		"list": {
			"List configured packages and local preparations.",
			"nomade-dist list --json --pretty\n",
		},
		"doctor": {
			"Remote permissions are not checked.",
			"nomade-dist doctor --json --pretty\n",
		},
	}

	for command, fragments := range tests {
		t.Run(command, func(t *testing.T) {
			t.Parallel()

			_, page, _ := runCLI(t.TempDir(), command, "--help")

			for _, fragment := range fragments {
				if !strings.Contains(page, fragment) {
					t.Errorf("missing guidance %q", fragment)
				}
			}
		})
	}
}
