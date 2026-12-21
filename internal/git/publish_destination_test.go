package git

import (
	"context"
	"errors"
	"testing"
)

func assertInvalidPublishDestination(t *testing.T, err error) {
	t.Helper()

	const expected = "publish requires a literal URL or explicit repository path"

	if err == nil {
		t.Fatal("expected publication destination to be rejected")
	}

	if err.Error() != expected {
		t.Fatalf("expected %q, got %q", expected, err)
	}
}

func TestCheckPublishDestinationAcceptsLiteralDestinations(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)

	tests := []struct {
		name   string
		remote string
	}{
		{
			name:   "relative repository path",
			remote: "../distribution.git",
		},
		{
			name:   "explicit local path",
			remote: "./distribution.git",
		},
		{
			name:   "HTTPS URL",
			remote: "https://example.invalid/logger.git",
		},
		{
			name:   "SSH URL",
			remote: "ssh://git@example.invalid/logger.git",
		},
		{
			name:   "SSH shorthand",
			remote: "git@example.invalid:logger.git",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repository.CheckPublishDestination(
				context.Background(),
				tt.remote,
			)

			if err != nil {
				t.Fatalf("expected valid destination, got %v", err)
			}
		})
	}
}

func TestCheckPublishDestinationRejectsRemoteAlias(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	_, err := repository.Run(
		ctx,
		"remote",
		"add",
		"origin",
		"../distribution.git",
	)
	if err != nil {
		t.Fatalf("configure remote alias: %v", err)
	}

	err = repository.CheckPublishDestination(ctx, "origin")

	assertInvalidPublishDestination(t, err)
}

func TestCheckPublishDestinationRejectsRewrittenURL(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	const remote = "https://example.invalid/logger.git"

	_, err := repository.Run(
		ctx,
		"config",
		"--local",
		"url.https://mirror.invalid/.insteadOf",
		"https://example.invalid/",
	)
	if err != nil {
		t.Fatalf("configure URL rewriting: %v", err)
	}

	resolved, err := repository.Run(
		ctx,
		"ls-remote",
		"--get-url",
		"--",
		remote,
	)
	if err != nil {
		t.Fatalf("resolve configured URL: %v", err)
	}

	if resolved != "https://mirror.invalid/logger.git" {
		t.Fatalf("unexpected rewritten URL: %q", resolved)
	}

	err = repository.CheckPublishDestination(ctx, remote)

	assertInvalidPublishDestination(t, err)
}

func TestCheckPublishDestinationRejectsUnsupportedProtocols(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)
	ctx := context.Background()

	tests := []struct {
		name   string
		remote string
	}{
		{
			name:   "HTTP",
			remote: "http://example.invalid/logger.git",
		},
		{
			name:   "FTP",
			remote: "ftp://example.invalid/logger.git",
		},
		{
			name:   "Git protocol",
			remote: "git://example.invalid/logger.git",
		},
		{
			name:   "unknown protocol",
			remote: "unknown://example.invalid/logger.git",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repository.CheckPublishDestination(ctx, tt.remote)

			if !errors.Is(err, ErrUnsupportedRemoteProtocol) {
				t.Fatalf(
					"expected ErrUnsupportedRemoteProtocol, got %v",
					err,
				)
			}
		})
	}
}

func TestCheckPublishDestinationPreservesCancellation(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := repository.CheckPublishDestination(
		ctx,
		"https://example.invalid/logger.git",
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestCheckPublishDestinationPreservesGitErrors(t *testing.T) {
	isolateGitConfig(t)

	repository := newTestRepository(t)

	corruptGitConfig(t, repository)

	err := repository.CheckPublishDestination(
		context.Background(),
		"https://example.invalid/logger.git",
	)

	if err == nil {
		t.Fatal("expected Git configuration failure")
	}

	var commandErr *CommandError

	if !errors.As(err, &commandErr) {
		t.Fatalf("expected CommandError, got %T: %v", err, err)
	}

	if commandErr.Command != "ls-remote" {
		t.Fatalf(
			"expected ls-remote command error, got %q",
			commandErr.Command,
		)
	}
}
