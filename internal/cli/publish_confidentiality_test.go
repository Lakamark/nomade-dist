package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

func TestPublishFailureProtectsGenericGitDiagnostics(t *testing.T) {
	t.Parallel()

	const marker = "dt27-private-publication"

	commandErr := &git.CommandError{
		Command: "rev-parse",
		Err:     errors.New(marker),
	}

	tests := []struct {
		name string
		err  error
	}{
		{
			name: "direct Git error",
			err:  commandErr,
		},
		{
			name: "wrapped Git error",
			err: fmt.Errorf(
				"verify preparation: %w",
				commandErr,
			),
		},
		{
			name: "joined Git error",
			err: errors.Join(
				commandErr,
				errors.New("additional failure"),
			),
		},
		{
			name: "cleanup error",
			err: &git.CleanupError{
				Err: commandErr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var stderr bytes.Buffer

			code := reportPublishFailure(tt.err, &stderr)

			if code != exitFailure {
				t.Fatalf(
					"expected exit code %d, got %d",
					exitFailure,
					code,
				)
			}

			output := stderr.String()

			if strings.Contains(output, marker) {
				t.Error("sensitive publication diagnostic exposed")
			}

			if strings.TrimSpace(output) == "" {
				t.Error("expected a safe publication diagnostic")
			}
		})
	}
}

func TestPublishProtectsMissingConfigurationDuringRecheck(t *testing.T) {
	isolatePublicationEnvironment(t)

	ctx := context.Background()

	fixture := newStatusFixture(t)

	// Create the initial distribution.
	fixture.commitPackage("Version 1", "Initial version")

	original := fixture.extractPackage()

	fixture.createDistribution(original)
	fixture.commitPackage("Version 2", "Update core")
	fixture.writeConfiguration()

	// Prepare a valid update.
	code, _, diagnostics := runCLI(
		fixture.directory,
		"prepare",
		"core",
	)

	if code != exitSuccess {
		t.Fatalf("prepare package: %s", diagnostics)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	cmd := newPackageCommand(
		display{},
		fixture.directory,
		"core",
		&stdout,
		&stderr,
		options{
			publish: true,
			yes:     true,
		},
	)

	// Complete the inspection before configuration removal.
	if code := cmd.loadPackage(ctx); code != exitSuccess {
		t.Fatal("unable to load package")
	}

	if code := cmd.extractPackage(ctx); code != exitSuccess {
		t.Fatal("unable to extract package")
	}

	if code := cmd.checkPreparation(ctx); code != exitSuccess {
		t.Fatal("unable to verify preparation")
	}

	if code := cmd.inspectPackage(ctx); code != exitSuccess {
		t.Fatal("unable to inspect package")
	}

	// Simulate configuration removal after inspection.
	if err := os.Remove(cmd.configPath); err != nil {
		t.Fatalf("remove test configuration: %v", err)
	}

	stdout.Reset()
	stderr.Reset()

	code = cmd.publishPackage(ctx)

	if code != exitFailure {
		t.Fatalf("expected publication failure, got %d", code)
	}

	if stdout.Len() != 0 {
		t.Error("unexpected publication output")
	}

	output := stderr.String()

	if strings.Contains(output, fixture.directory) {
		t.Error("private configuration path exposed")
	}

	const want = "publish: unable to load nomade-dist.json\n"

	if output != want {
		t.Errorf("expected safe diagnostic %q", want)
	}

	// The preparation must remain available for recovery.
	target, err := fixture.repository.PreparedTarget(
		ctx,
		cmd.snapshot,
	)
	if err != nil {
		t.Fatalf("read preparation: %v", err)
	}

	if target != original {
		t.Fatal("publication changed the prepared target")
	}

	// The remote distribution must remain unchanged.
	remote, err := fixture.repository.Run(
		ctx,
		"--git-dir=../distribution.git",
		"rev-parse",
		"refs/heads/main",
	)
	if err != nil {
		t.Fatalf("read remote branch: %v", err)
	}

	if remote != original {
		t.Fatal("publication modified the remote distribution")
	}
}
