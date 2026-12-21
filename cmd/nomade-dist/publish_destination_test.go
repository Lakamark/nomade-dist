package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/Lakamark/nomade-dist/internal/git"
)

// isolatePublicationEnvironment restricts publication tests
// to local repositories and isolates inherited Git configuration.
//
// Tests using this helper must not run in parallel.
func isolatePublicationEnvironment(t *testing.T) {
	t.Helper()

	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")
	t.Setenv("GIT_ALLOW_PROTOCOL", "file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")
}

func TestPublishPreparedKeepsExplicitPushDestination(t *testing.T) {
	isolatePublicationEnvironment(t)

	f, preparation, expected := newPreparedPublicationFixture(t)
	ctx := context.Background()

	runGit := func(args ...string) string {
		t.Helper()

		output, err := f.repository.Run(ctx, args...)
		if err != nil {
			t.Fatal(err)
		}

		return output
	}

	const secondary = "../secondary.git"

	runGit(
		"clone",
		"--bare",
		preparation.Remote,
		secondary,
	)

	runGit(
		"config",
		"--local",
		"url."+secondary+".pushInsteadOf",
		preparation.Remote,
	)

	runGit("remote", "add", "control", preparation.Remote)

	resolved := runGit("remote", "get-url", "--push", "control")
	if resolved != secondary {
		t.Fatalf("unexpected control destination: %q", resolved)
	}

	runGit("remote", "remove", "control")

	before := runGit("remote")

	err := f.repository.PublishPrepared(ctx, preparation, expected)
	if err != nil {
		t.Fatalf("publication failed: %v", err)
	}

	actual := runGit(
		"--git-dir="+preparation.Remote,
		"rev-parse",
		"refs/heads/main",
	)

	if actual != preparation.Commit {
		t.Fatalf("unexpected publication target: %s", actual)
	}

	unchanged := runGit(
		"--git-dir="+secondary,
		"rev-parse",
		"refs/heads/main",
	)

	if unchanged != expected {
		t.Fatal("secondary repository was modified")
	}

	if runGit("remote") != before {
		t.Fatal("publication changed permanent remotes")
	}
}

func TestPublishPreparedRespectsTransportRestrictions(t *testing.T) {
	tests := []struct {
		name             string
		filePolicy       string
		allowedProtocols string
	}{
		{
			name:             "repository denies file transport",
			filePolicy:       "never",
			allowedProtocols: "file",
		},
		{
			name:             "environment denies file transport",
			filePolicy:       "always",
			allowedProtocols: "https",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolatePublicationEnvironment(t)

			f, preparation, first := newPreparedPublicationFixture(t)
			ctx := context.Background()

			_, err := f.repository.Run(
				ctx,
				"config",
				"--local",
				"protocol.file.allow",
				tt.filePolicy,
			)
			if err != nil {
				t.Fatal(err)
			}

			t.Setenv("GIT_ALLOW_PROTOCOL", tt.allowedProtocols)

			err = f.repository.PublishPrepared(ctx, preparation, first)

			if !errors.Is(err, git.ErrPublishUncertain) {
				t.Fatalf("expected uncertain publication error, got %v", err)
			}

			var exitErr *exec.ExitError

			if !errors.As(err, &exitErr) {
				t.Fatalf("expected Git process failure, got %T", err)
			}

			if !bytes.Contains(
				exitErr.Stderr,
				[]byte("transport 'file' not allowed"),
			) {
				t.Fatal("expected Git to reject file transport")
			}

			assertPublicationRecovery(t, f, preparation, first, first)
		})
	}
}
