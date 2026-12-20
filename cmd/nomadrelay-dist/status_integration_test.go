package main

import (
	"strings"
	"testing"
)

func TestRunStatusReportsRemoteInspectionFailure(t *testing.T) {
	t.Parallel()

	fixture := newStatusFixture(t)

	fixture.commitPackage("Core content", "Add core package")
	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI(
		fixture.directory,
		"status",
		"core",
	)

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, `inspect package "core"`) {
		t.Fatalf("expected remote inspection error, got %q", stderr)
	}
}

func TestRunStatusReportsExtractionFailureOutsideGitRepository(t *testing.T) {
	t.Parallel()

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

	exitCode, stdout, stderr := runCLI(
		directory,
		"status",
		"core",
	)

	if exitCode != 1 {
		t.Fatalf("expected exit code 1, got %d", exitCode)
	}

	if stdout != "" {
		t.Fatalf("expected empty stdout, got %q", stdout)
	}

	if !strings.Contains(stderr, `extract package "core"`) {
		t.Fatalf("expected package extraction error, got %q", stderr)
	}
}

func TestRunStatusReportsUpToDate(t *testing.T) {
	t.Parallel()

	fixture := newStatusFixture(t)

	fixture.commitPackage("Core content", "Add core package")

	extractedCommit := fixture.extractPackage()

	fixture.createDistribution(extractedCommit)
	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI(
		fixture.directory,
		"status",
		"core",
	)

	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", exitCode, stderr)
	}

	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	const expected = "core: up to date\n"

	if stdout != expected {
		t.Fatalf("expected stdout %q, got %q", expected, stdout)
	}
}

func TestRunStatusReportsUpdateAvailable(t *testing.T) {
	t.Parallel()

	fixture := newStatusFixture(t)

	fixture.commitPackage("Version 1", "Initial package")
	fixture.createDistribution(fixture.extractPackage())

	fixture.commitPackage("Version 2", "Update package")
	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI(
		fixture.directory,
		"status",
		"core",
	)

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

func TestRunStatusReportsDistributionAhead(t *testing.T) {
	t.Parallel()

	fixture := newStatusFixture(t)

	fixture.commitPackage("Version 1", "Initial package")
	fixture.createDistribution(fixture.extractPackage())

	fixture.commitDistribution("Version 2", "Update distribution")
	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI(
		fixture.directory,
		"status",
		"core",
	)

	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", exitCode, stderr)
	}

	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	const expected = "core: distribution ahead\n"

	if stdout != expected {
		t.Fatalf("expected stdout %q, got %q", expected, stdout)
	}
}

func TestRunStatusReportsDiverged(t *testing.T) {
	t.Parallel()

	fixture := newStatusFixture(t)

	fixture.commitPackage("Version 1", "Initial package")
	fixture.createDistribution(fixture.extractPackage())

	fixture.commitPackage("Local version", "Update local package")
	fixture.commitDistribution("Remote version", "Update distribution")

	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI(
		fixture.directory,
		"status",
		"core",
	)

	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", exitCode, stderr)
	}

	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	const expected = "core: diverged histories\n"

	if stdout != expected {
		t.Fatalf("expected stdout %q, got %q", expected, stdout)
	}
}

func TestRunStatusReportsUnrelated(t *testing.T) {
	t.Parallel()

	fixture := newStatusFixture(t)

	fixture.commitPackage("Version 1", "Initial package")
	fixture.createUnrelatedDistribution("Version 1")
	fixture.writeConfiguration()

	exitCode, stdout, stderr := runCLI(
		fixture.directory,
		"status",
		"core",
	)

	if exitCode != 0 {
		t.Fatalf("expected exit code 0, got %d: %s", exitCode, stderr)
	}

	if stderr != "" {
		t.Fatalf("expected empty stderr, got %q", stderr)
	}

	const expected = "core: unrelated histories\n"

	if stdout != expected {
		t.Fatalf("expected stdout %q, got %q", expected, stdout)
	}
}
