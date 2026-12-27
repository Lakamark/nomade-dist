package cli

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestRunDisplaysInitializationHelp verifies that both help
// options display initialization-specific documentation
// without requiring Git access or package configuration.
func TestRunDisplaysInitializationHelp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "long help option",
			args: []string{"init", "--help"},
		},
		{
			name: "short help option",
			args: []string{"init", "-h"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(
				t.TempDir(),
				tt.args...,
			)

			if code != exitSuccess {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitSuccess,
					code,
				)
			}

			if stderr != "" {
				t.Fatalf("unexpected stderr: %q", stderr)
			}

			want := "NomadeDist " + version + "\n\n" +
				"Initialize an empty remote repository.\n\n" +
				"Usage:\n" +
				"  nomade-dist init <package> [--dry-run | --yes]"

			if !strings.HasPrefix(stdout, want) {
				t.Fatalf(
					"expected initialization help header %q, got %q",
					want,
					stdout,
				)
			}
		})
	}
}

// TestInitializationHelpArguments verifies that initialization
// documents the required package identifier and its configuration
// source using the shared help column alignment.
func TestInitializationHelpArguments(t *testing.T) {
	t.Parallel()

	const want = "\n\nArguments:\n" +
		"  <package>   Package identifier from nomade-dist.json"

	got := renderCommandHelpPage(
		commandSyntax["init"],
		initializationHelp(),
		false,
	)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected initialization arguments %q, got %q",
			want,
			got,
		)
	}
}

// TestInitializationHelpOptions verifies that initialization
// clearly distinguishes a read-only publication preview from
// an explicitly authorized remote push.
func TestInitializationHelpOptions(t *testing.T) {
	t.Parallel()

	const want = "\n\nOptions:\n" +
		"  --dry-run   Preview initialization without pushing\n" +
		"  --yes       Push the initial branch without confirmation"

	got := renderCommandHelpPage(
		commandSyntax["init"],
		initializationHelp(),
		false,
	)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected initialization options %q, got %q",
			want,
			got,
		)
	}
}

// TestInitializationHelpOutputOptions verifies that initialization
// exposes the shared command output options.
func TestInitializationHelpOutputOptions(t *testing.T) {
	t.Parallel()

	const want = "\n\nOutput options:\n" +
		"  --plain     Use plain text output\n" +
		"  --json      Output results as JSON\n" +
		"  --pretty    Indent JSON output\n" +
		"  --no-color  Disable colored output\n" +
		"  --verbose   Display additional information"

	got := renderCommandHelpPage(
		commandSyntax["init"],
		initializationHelp(),
		false,
	)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected initialization output options %q, got %q",
			want,
			got,
		)
	}
}

// TestInitializationHelpExamples verifies that initialization
// documentation presents preview commands before the interactive
// publication example.
func TestInitializationHelpExamples(t *testing.T) {
	t.Parallel()

	const want = "\n\nExamples:\n" +
		"  nomade-dist init logger --dry-run\n" +
		"  nomade-dist init logger --dry-run --json --pretty\n" +
		"  nomade-dist init logger"

	got := renderCommandHelpPage(
		commandSyntax["init"],
		initializationHelp(),
		false,
	)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected initialization examples %q, got %q",
			want,
			got,
		)
	}
}

// TestInitializationHelpWarning verifies that users are informed
// about historical content and destination verification before
// publishing an extracted package.
func TestInitializationHelpWarning(t *testing.T) {
	t.Parallel()

	const want = "\n\nWarning:\n" +
		"  Initialization publishes the extracted package history.\n" +
		"  Deleted files and sensitive data may remain in past commits.\n" +
		"  Verify the destination and history before publishing."

	got := renderCommandHelpPage(
		commandSyntax["init"],
		initializationHelp(),
		false,
	)

	if !strings.Contains(got, want) {
		t.Fatalf(
			"expected initialization warning %q, got %q",
			want,
			got,
		)
	}
}

// TestInitializationHelpFooter verifies that command-specific
// documentation provides a reference to the general help page.
func TestInitializationHelpFooter(t *testing.T) {
	t.Parallel()

	const want = "\n\nRun \"nomade-dist --help\" for general information."

	got := renderCommandHelpPage(
		commandSyntax["init"],
		initializationHelp(),
		false,
	)

	if !strings.HasSuffix(got, want) {
		t.Fatalf(
			"expected initialization footer %q, got %q",
			want,
			got,
		)
	}
}

// TestRunCommandHelpReportsWriteFailure verifies that individual
// command help pages propagate
// output failures through the CLI exit code and diagnostics.
func TestRunCommandHelpReportsWriteFailure(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "initialization long help",
			args: []string{"init", "--help"},
		},
		{
			name: "initialization short help",
			args: []string{"init", "-h"},
		},
		{
			name: "status long help",
			args: []string{"status", "--help"},
		},
		{
			name: "status short help",
			args: []string{"status", "-h"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr strings.Builder

			stdout := failingOutputWriter{
				err: errors.New("simulated output failure"),
			}

			code := run(
				context.Background(),
				t.TempDir(),
				tt.args,
				stdout,
				&stderr,
			)

			if code != exitFailure {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitFailure,
					code,
				)
			}

			if !strings.Contains(stderr.String(), "unable to write command help") {
				t.Fatalf(
					"expected command help failure diagnostic, got %q",
					stderr.String(),
				)
			}
		})
	}
}

// TestRunDisplaysPublicationHelp verifies that both help options
// display publication-specific documentation without requiring
// Git access, package configuration or an existing preparation.
func TestRunDisplaysPublicationHelp(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
	}{
		{
			name: "long help option",
			args: []string{"publish", "--help"},
		},
		{
			name: "short help option",
			args: []string{"publish", "-h"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			code, stdout, stderr := runCLI(
				t.TempDir(),
				tt.args...,
			)

			if code != exitSuccess {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitSuccess,
					code,
				)
			}

			if stderr != "" {
				t.Fatalf("unexpected stderr: %q", stderr)
			}

			want := "NomadeDist " + version + "\n\n" +
				"Publish a prepared package update.\n\n" +
				"Usage:\n" +
				"  nomade-dist publish <package> [--dry-run | --yes]"

			if !strings.HasPrefix(stdout, want) {
				t.Fatalf(
					"expected publication help header %q, got %q",
					want,
					stdout,
				)
			}
		})
	}
}
