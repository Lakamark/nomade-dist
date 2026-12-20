package main

import (
	"strings"
	"testing"
)

func TestRunStatusReportsMissingConfiguration(t *testing.T) {
	directory := t.TempDir()

	exitCode, stdout, stderr := runCLI(directory, "status", "core")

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
	directory := t.TempDir()

	writeConfigurationFile(t, directory, `{"packages":}`)

	exitCode, stdout, stderr := runCLI(directory, "status", "core")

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
	directory := t.TempDir()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			}
		}
	}`

	writeConfigurationFile(t, directory, input)

	exitCode, stdout, stderr := runCLI(directory, "status", "unknown")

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
