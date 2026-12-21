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

// TestPublishProtectsMissingConfigurationDuringRecheck verifies
// that a missing configuration prevents publication without
// exposing private filesystem paths or losing preparation data.
func TestPublishProtectsMissingConfigurationDuringRecheck(t *testing.T) {
	f := newPublicationFixture(t)

	// Simulate configuration removal after inspection.
	if err := os.Remove(f.cmd.configPath); err != nil {
		t.Fatalf("remove test configuration: %v", err)
	}

	code := f.cmd.publishPackage(context.Background())

	if code != exitFailure {
		t.Fatalf("expected publication failure, got %d", code)
	}

	if f.stdout.Len() != 0 {
		t.Error("unexpected publication output")
	}

	output := f.stderr.String()

	if strings.Contains(output, f.directory) {
		t.Error("private configuration path exposed")
	}

	const want = "publish: unable to load nomade-dist.json\n"

	if output != want {
		t.Errorf("expected safe diagnostic %q", want)
	}

	if f.cmd.result.Pushed {
		t.Error("publication incorrectly marked as successful")
	}

	f.assertPreparationPreserved()
	f.assertRemoteUnchanged()
}
