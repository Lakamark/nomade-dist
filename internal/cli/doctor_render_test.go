package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// TestRichDoctorDisplaysBrandedHeading verifies that interactive
// diagnostics display the shared NomadeDist heading.
func TestRichDoctorDisplaysBrandedHeading(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	checks := []check{
		{
			Name:   "Git",
			OK:     true,
			Detail: "Available",
		},
	}

	var out bytes.Buffer

	if err := ui.writeDoctorResults(&out, checks, options{}); err != nil {
		t.Fatalf("write doctor results: %v", err)
	}

	expected := "NomadeDist  ›  Environment diagnostics"

	if !strings.Contains(out.String(), expected) {
		t.Errorf(
			"expected diagnostics heading %q in %q",
			expected,
			out.String(),
		)
	}
}

// TestRichDoctorDisplaysDiagnosticTable verifies that interactive
// diagnostics display successful and failed checks in a table.
func TestRichDoctorDisplaysDiagnosticTable(t *testing.T) {
	t.Parallel()

	ui := display{
		rich:  true,
		color: false,
	}

	checks := []check{
		{
			Name:   "Git",
			OK:     true,
			Detail: "Available",
		},
		{
			Name:   "History",
			OK:     false,
			Detail: "Shallow",
		},
	}

	var out bytes.Buffer

	if err := ui.writeDoctorResults(&out, checks, options{}); err != nil {
		t.Fatalf("write doctor results: %v", err)
	}

	output := strings.Join(strings.Fields(out.String()), " ")

	expectedRows := []string{
		"│ STATUS │ CHECK │ DETAILS │",
		"│ ✓ │ Git │ Available │",
		"│ ✗ │ History │ Shallow │",
	}

	for _, expected := range expectedRows {
		if !strings.Contains(output, expected) {
			t.Errorf("missing diagnostic row %q", expected)
		}
	}
}

// TestDoctorDisplaysShortHeadOnlyInRichMode verifies that
// interactive diagnostics abbreviate the repository revision
// while plain and JSON outputs preserve the full identifier.
func TestDoctorDisplaysShortHeadOnlyInRichMode(t *testing.T) {
	t.Parallel()

	const revision = "2c09f748abbe9a8131e6b23cca5805db4c6c8113"

	tests := []struct {
		name  string
		ui    display
		opts  options
		short bool
	}{
		{
			name:  "interactive",
			ui:    display{rich: true},
			short: true,
		},
		{
			name: "plain",
			ui:   display{},
		},
		{
			name: "json",
			opts: options{json: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			checks := []check{
				{
					Name:   "Repository HEAD",
					OK:     true,
					Detail: revision,
				},
			}

			var out bytes.Buffer

			err := tt.ui.writeDoctorResults(
				&out,
				checks,
				tt.opts,
			)
			if err != nil {
				t.Fatalf("write doctor results: %v", err)
			}

			output := out.String()

			if tt.short {
				normalized := strings.Join(
					strings.Fields(output),
					" ",
				)

				if !strings.Contains(normalized, "│ 2c09f74 │") {
					t.Errorf("expected abbreviated revision in %q", output)
				}

				return
			}

			if !strings.Contains(output, revision) {
				t.Errorf("expected full revision in %q", output)
			}
		})
	}
}

// TestRichDoctorDisplaysSuccessfulSummary verifies that
// successful diagnostics include a completion summary
// with the total number of checks and elapsed time.
func TestRichDoctorDisplaysSuccessfulSummary(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	f.writeConfiguration()

	ui := display{
		rich:  true,
		color: false,
	}

	var out bytes.Buffer
	var diag bytes.Buffer

	code := ui.doctor(
		context.Background(),
		f.directory,
		&out,
		&diag,
		options{},
	)

	if code != exitSuccess {
		t.Fatalf("doctor failed: %s", diag.String())
	}

	expected := "\n  ✓ All 6 checks passed in "

	if !strings.Contains(diag.String(), expected) {
		t.Errorf(
			"expected diagnostic summary %q in %q",
			expected,
			diag.String(),
		)
	}
}

// TestRichDoctorDisplaysFailureSummary verifies that a missing
// configuration produces a diagnostic failure summary while
// preserving the command failure exit code.
func TestRichDoctorDisplaysFailureSummary(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")

	ui := display{
		rich:  true,
		color: false,
	}

	var out bytes.Buffer
	var diag bytes.Buffer

	code := ui.doctor(
		context.Background(),
		f.directory,
		&out,
		&diag,
		options{},
	)

	if code != exitFailure {
		t.Fatalf("expected failure exit code, got %d", code)
	}

	expected := "\n  ✗ 1 of 6 checks failed in "

	if !strings.Contains(diag.String(), expected) {
		t.Errorf(
			"expected failure summary %q in %q",
			expected,
			diag.String(),
		)
	}

	if strings.Contains(diag.String(), "checks passed") {
		t.Error("unexpected success summary after diagnostic failure")
	}
}

// TestDoctorLocalChecks verifies that local diagnostics preserve
// machine-readable JSON and undecorated plain text output.
func TestDoctorLocalChecks(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	f.writeConfiguration()

	t.Run("json", func(t *testing.T) {
		code, out, diag := runCLI(
			f.directory,
			"doctor",
			"--json",
		)

		if code != exitSuccess {
			t.Fatalf("unexpected exit code: %d", code)
		}

		if diag != "" {
			t.Errorf("unexpected diagnostic output: %q", diag)
		}

		var checks []check

		if err := json.Unmarshal([]byte(out), &checks); err != nil {
			t.Fatalf("invalid diagnostic JSON: %v", err)
		}

		if len(checks) < 6 {
			t.Errorf("expected at least 6 checks, got %d", len(checks))
		}
	})

	t.Run("plain", func(t *testing.T) {
		code, out, diag := runCLI(
			t.TempDir(),
			"doctor",
			"--plain",
		)

		if code != exitFailure {
			t.Fatalf("unexpected exit code: %d", code)
		}

		if diag != "" {
			t.Errorf("unexpected diagnostic output: %q", diag)
		}

		if !strings.Contains(out, "FAIL Configuration") {
			t.Errorf("expected missing configuration: %q", out)
		}

		for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
			if !strings.HasPrefix(line, "OK ") &&
				!strings.HasPrefix(line, "FAIL ") {
				t.Errorf("unexpected plain diagnostic line: %q", line)
			}
		}

		if strings.Contains(out, "\x1b") {
			t.Error("unexpected ANSI escape sequence in plain output")
		}
	})
}
