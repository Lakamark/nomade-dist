package cli

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

func TestInventoryAndPartialStatus(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("First", "Initial")
	f.createDistribution(f.extractPackage())
	f.commitPackage("Second", "Update")
	writeConfigurationFile(t, f.directory, `{"packages":{
		"missing":{"prefix":"packages/core","remote":"../missing.git","branch":"main"},
		"core":{"prefix":"packages/core","remote":"../distribution.git","branch":"main"}
	}}`)
	if code, _, diag := runCLI(f.directory, "prepare", "core"); code != 0 {
		t.Fatal(diag)
	}

	var rows []item
	code, out, diag := runCLI(f.directory, "list", "--json")
	if code != 0 || diag != "" || json.Unmarshal([]byte(out), &rows) != nil ||
		len(rows) != 2 || rows[0].Package != "core" || rows[0].State != "yes" || rows[1].State != "no" {
		t.Fatalf("unexpected inventory: %d %q %q", code, out, diag)
	}
	code, out, diag = runCLI(f.directory, "status", "--all", "--json")
	if code != 1 || !strings.Contains(diag, "missing") || json.Unmarshal([]byte(out), &rows) != nil ||
		len(rows) != 2 || rows[0].Status != "update available" || rows[1].Status != "failed" {
		t.Fatalf("unexpected partial result: %d %q %q", code, out, diag)
	}

	f.writeConfiguration()
	code, out, diag = runCLI(f.directory, "status", "--all", "--plain")
	if code != 0 || out != "core: update available\n" || diag != "" {
		t.Fatalf("unexpected plain results: %d %q %q", code, out, diag)
	}
}

func TestInventoryUsage(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"doctor", "core"}, {"list", "core"}, {"status", "--all", "core"},
		{"status", "--all", "--all"}, {"publish", "--all", "--yes"}, {"prepare", "--all"},
	} {
		if code, _, _ := runCLI(t.TempDir(), args...); code != 2 {
			t.Errorf("expected invalid usage for %q, got %d", args, code)
		}
	}
}

func TestInventoryRejectsInvalidFlags(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		{"list", "--yes"}, {"list", "--json", "--plain"}, {"doctor", "--dry-run"},
		{"publish", "core", "--yes", "--yes"}, {"discard", "core", "--yes"},
	} {
		if code, _, _ := runCLI(t.TempDir(), args...); code != 2 {
			t.Fatalf("expected usage error for %q", args)
		}
	}
}

// TestRichInventoryDisplaysTitle verifies that interactive
// package listings include a descriptive inventory heading.
func TestRichInventoryDisplaysTitle(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	writeConfigurationFile(t, f.directory, `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../distribution.git",
				"branch": "main"
			}
		}
	}`)

	var out strings.Builder
	var diag strings.Builder

	ui := display{rich: true}

	code := ui.inventory(
		context.Background(),
		f.directory,
		&out,
		&diag,
		options{},
	)

	if code != exitSuccess {
		t.Fatalf("inventory failed: %s", diag.String())
	}

	if !strings.Contains(out.String(), "Package inventory") {
		t.Fatalf("missing inventory heading: %q", out.String())
	}
}

// TestRichInventoryOmitsCompletionMessage verifies that
// interactive inventory listings retain their loading feedback
// without displaying a redundant completion message.
func TestRichInventoryOmitsCompletionMessage(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	writeConfigurationFile(t, f.directory, `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../distribution.git",
				"branch": "main"
			}
		}
	}`)

	ui := display{rich: true}

	var out strings.Builder
	var diag strings.Builder

	code := ui.inventory(
		context.Background(),
		f.directory,
		&out,
		&diag,
		options{},
	)

	if code != exitSuccess {
		t.Fatalf("inventory failed: %s", diag.String())
	}

	feedback := diag.String()

	if !strings.Contains(feedback, "Reading preparations") {
		t.Errorf("missing loading feedback in %q", feedback)
	}

	if strings.Contains(feedback, "Inventory complete") {
		t.Errorf("unexpected completion message in %q", feedback)
	}

	if !strings.Contains(feedback, "\n  ✓ 1 package found in ") {
		t.Errorf("missing aligned inventory summary in %q", feedback)
	}
}

// TestRichStatusAllSuccessfulSummary verifies that a successful
// inspection displays the interactive completion summary.
//
// An available package update remains a successful inspection.
func TestRichStatusAllSuccessfulSummary(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial package")
	f.createDistribution(f.extractPackage())
	f.commitPackage("Second", "Update package")
	f.writeConfiguration()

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

	if code != exitSuccess {
		t.Fatalf(
			"expected successful inspection, got %d: %s",
			code,
			diag.String(),
		)
	}

	if !strings.Contains(out.String(), "update available") {
		t.Errorf("missing update status: %q", out.String())
	}

	assertDistributionSummary(
		t,
		out.String(),
		diag.String(),
		"✓ 1 package inspected",
	)
}

// TestRichStatusAllPartialFailureSummary verifies that successful
// and failed inspections contribute to the final summary while
// preserving the failure exit code.
func TestRichStatusAllPartialFailureSummary(t *testing.T) {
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

	if !strings.Contains(output, "✓ up to date") {
		t.Errorf("missing successful inspection: %q", output)
	}

	if !strings.Contains(output, "✗ failed") {
		t.Errorf("missing failed inspection: %q", output)
	}

	assertDistributionSummary(
		t,
		output,
		diag.String(),
		"⚠ 1 of 2 packages inspected successfully",
	)
}

// TestRichStatusAllCompleteFailureSummary verifies that a
// failed inspection of every package produces an explicit
// failure summary and retains all failed inventory rows.
func TestRichStatusAllCompleteFailureSummary(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)

	f.commitPackage("First", "Initial package")

	writeConfigurationFile(t, f.directory, `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "../missing-core.git",
				"branch": "main"
			},
			"toolkit": {
				"prefix": "packages/core",
				"remote": "../missing-toolkit.git",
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
		t.Fatalf("expected complete failure, got %d", code)
	}

	output := out.String()

	if count := strings.Count(output, "✗ failed"); count != 2 {
		t.Errorf(
			"expected two failed inspections, got %d: %q",
			count,
			output,
		)
	}

	assertDistributionSummary(
		t,
		output,
		diag.String(),
		"✗ All 2 package inspections failed",
	)
}

// assertDistributionSummary verifies that the interactive
// distribution summary appears exactly once on stderr with
// consistent indentation and a two-decimal elapsed duration.
//
// The summary must never be included in the package table
// written to stdout.
func assertDistributionSummary(
	t *testing.T,
	output string,
	feedback string,
	expected string,
) {
	t.Helper()

	if strings.Contains(output, expected) {
		t.Error("unexpected distribution summary on stdout")
	}

	if strings.Contains(feedback, "Inventory complete") {
		t.Error("unexpected inventory completion message")
	}

	pattern := regexp.MustCompile(
		`\n  ` +
			regexp.QuoteMeta(expected) +
			` in [0-9]+\.[0-9]{2}s\n$`,
	)

	if !pattern.MatchString(feedback) {
		t.Errorf(
			"missing or malformed distribution summary\nwant: %q\ngot:  %q",
			expected,
			feedback,
		)
	}

	if count := strings.Count(feedback, expected); count > 1 {
		t.Errorf("expected one summary, got %d", count)
	}
}
