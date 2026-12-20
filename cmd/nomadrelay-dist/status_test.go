package main

import (
	"strings"
	"testing"
)

func TestRunStatusReportsMissingConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "nomadrelay-dist.json") {
		t.Fatalf("expected configuration path in stderr, got %q", stderr)
	}
}

func TestRunStatusReportsInvalidConfiguration(t *testing.T) {
	t.Chdir(t.TempDir())

	writeConfigurationFile(t, `{"packages":}`)

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "nomadrelay-dist.json") {
		t.Fatalf("expected configuration path, got %q", stderr)
	}

	if !strings.Contains(stderr, "invalid character") {
		t.Fatalf("expected JSON syntax error, got %q", stderr)
	}
}

func TestRunStatusReportsUnknownPackage(t *testing.T) {
	t.Chdir(t.TempDir())

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(t, input)

	exitCode, stdout, stderr := runCLI("status", "unknown")

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, "package not found") {
		t.Fatalf("expected package lookup error, got %q", stderr)
	}

	if !strings.Contains(stderr, `"unknown"`) {
		t.Fatalf("expected package name in error, got %q", stderr)
	}
}

func TestRunStatusReportsUpdateAvailable(t *testing.T) {
	fixture := newStatusFixture(t)

	fixture.commitPackage("Version 1", "Initial package")
	fixture.createDistribution(fixture.extractPackage())

	fixture.commitPackage("Version 2", "Update package")
	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI("status", "core")

	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", exitCode, stderr)
	}

	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	const expected = "core: update available\n"

	if stdout != expected {
		t.Fatalf("expected stdout %q, got %q", expected, stdout)
	}
}
