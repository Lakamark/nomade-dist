package cli

import (
	"context"
	"strings"
	"testing"
)

// TestInitDryRunRejectsMissingConfiguration verifies that
// initialization requires a distribution configuration.
func TestInitDryRunRejectsMissingConfiguration(t *testing.T) {
	t.Parallel()

	code, stdout, stderr := runCLI(
		t.TempDir(),
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("unexpected output: %q", stdout)
	}

	if !strings.Contains(stderr, "nomade-dist.json") {
		t.Errorf("unexpected diagnostic: %q", stderr)
	}
}

// TestInitDryRunRejectsInvalidConfiguration verifies that
// malformed configuration prevents initialization.
func TestInitDryRunRejectsInvalidConfiguration(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()

	writeConfigurationFile(t, directory, `{"packages":}`)

	code, stdout, stderr := runCLI(
		directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("unexpected output: %q", stdout)
	}

	if !strings.Contains(stderr, "invalid configuration") {
		t.Errorf("unexpected diagnostic: %q", stderr)
	}
}

// TestInitDryRunRejectsUnknownPackage verifies that initialization
// cannot proceed with an unconfigured package.
func TestInitDryRunRejectsUnknownPackage(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.writeConfiguration()

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"unknown",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("unexpected output: %q", stdout)
	}

	if !strings.Contains(stderr, "package not found") {
		t.Errorf("unexpected diagnostic: %q", stderr)
	}

	if !strings.Contains(stderr, `"unknown"`) {
		t.Errorf("missing package name: %q", stderr)
	}
}

// TestInitDryRunRejectsRewrittenDestination verifies that Git
// URL rewriting cannot silently substitute the configured
// initialization destination.
func TestInitDryRunRejectsRewrittenDestination(t *testing.T) {
	t.Parallel()

	f := newInitializationFixture(t)

	_, err := f.repository.Run(
		context.Background(),
		"config",
		"--local",
		"url.../replacement.git.insteadOf",
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("unable to configure URL rewriting: %v", err)
	}

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("unexpected output: %q", stdout)
	}

	if !strings.Contains(
		stderr,
		"invalid initialization destination",
	) {
		t.Errorf("unexpected diagnostic: %q", stderr)
	}
}

// TestInitDryRunRejectsMissingSourceHistory verifies that
// initialization cannot publish a package without source history.
func TestInitDryRunRejectsMissingSourceHistory(t *testing.T) {
	t.Parallel()

	f := newStatusFixture(t)
	f.writeConfiguration()

	code, stdout, stderr := runCLI(
		f.directory,
		"init",
		"core",
		"--dry-run",
	)

	if code != exitFailure {
		t.Errorf("expected exit failure, got %d", code)
	}

	if stdout != "" {
		t.Errorf("unexpected output: %q", stdout)
	}

	if !strings.Contains(stderr, `extract package "core"`) {
		t.Errorf("unexpected extraction diagnostic: %q", stderr)
	}
}
