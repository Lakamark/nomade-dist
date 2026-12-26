package cli

import (
	"context"
	"encoding/json"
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

func TestDoctorLocalChecks(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.commitPackage("Initial", "Initial")
	f.writeConfiguration()
	code, out, diag := runCLI(f.directory, "doctor", "--json")
	var checks []check
	if code != 0 || diag != "" || json.Unmarshal([]byte(out), &checks) != nil || len(checks) < 6 {
		t.Fatalf("unexpected doctor results: %d %q %q", code, out, diag)
	}
	code, out, _ = runCLI(t.TempDir(), "doctor", "--plain")
	if code != 1 || !strings.Contains(out, "FAIL Configuration") {
		t.Fatalf("expected missing configuration: %d %q", code, out)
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
