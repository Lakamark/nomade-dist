package git

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestRepositoryIsRemoteEmptyReturnsTrueForEmptyRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)
	if err != nil {
		t.Fatalf("unable to inspect empty repository: %v", err)
	}

	if !empty {
		t.Fatal("expected an empty remote repository")
	}
}

func TestRepositoryIsRemoteEmptyReturnsFalseForExistingHistory(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	createTestCommit(t, remote, "Initial commit")

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)
	if err != nil {
		t.Fatalf("unable to inspect remote repository: %v", err)
	}

	if empty {
		t.Fatal("expected a non-empty remote repository")
	}
}

func TestRepositoryIsRemoteEmptyRejectsMissingRepository(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	local := newTestRepository(t)
	remote := filepath.Join(t.TempDir(), "missing.git")

	empty, err := local.IsRemoteEmpty(ctx, remote)

	if err == nil {
		t.Fatal("expected an error for a missing repository")
	}

	if empty {
		t.Fatal("an inaccessible repository must not be considered empty")
	}
}

func TestRepositoryIsRemoteEmptyRejectsCanceledContext(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if empty {
		t.Fatal("a canceled inspection must not report an empty repository")
	}
}

func TestRepositoryIsRemoteEmptyReturnsFalseForTagOnlyRepository(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	createTestCommit(t, remote, "Initial commit")

	if _, err := remote.Run(ctx, "tag", "v1.0.0"); err != nil {
		t.Fatalf("unable to create tag: %v", err)
	}

	if _, err := remote.Run(
		ctx,
		"update-ref",
		"-d",
		"refs/heads/main",
	); err != nil {
		t.Fatalf("unable to remove main branch: %v", err)
	}

	// Verify that the repository contains no remaining branches.
	branches, err := remote.Run(
		ctx,
		"for-each-ref",
		"--format=%(refname)",
		"refs/heads/",
	)
	if err != nil {
		t.Fatalf("unable to inspect branches: %v", err)
	}

	if branches != "" {
		t.Fatalf("expected no branches, got %q", branches)
	}

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)
	if err != nil {
		t.Fatalf("unable to inspect tag-only repository: %v", err)
	}

	if empty {
		t.Fatal("a repository containing a tag must not be considered empty")
	}
}

func TestRepositoryIsRemoteEmptyReturnsFalseWithoutMainBranch(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	createTestCommit(t, remote, "Initial commit")

	if _, err := remote.Run(
		ctx,
		"branch",
		"-m",
		"development",
	); err != nil {
		t.Fatalf("unable to rename branch: %v", err)
	}

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)
	if err != nil {
		t.Fatalf("unable to inspect remote repository: %v", err)
	}

	if empty {
		t.Fatal("a missing main branch must not imply an empty repository")
	}
}

func TestRepositoryIsRemoteEmptyRejectsInvalidRemotes(
	t *testing.T,
) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
		want   error
	}{
		{
			name:   "empty remote",
			remote: "",
			want:   ErrEmptyRemote,
		},
		{
			name:   "whitespace only",
			remote: "   ",
			want:   ErrEmptyRemote,
		},
		{
			name:   "leading whitespace",
			remote: " https://example.com/repository.git",
			want:   ErrInvalidRemote,
		},
		{
			name:   "trailing whitespace",
			remote: "https://example.com/repository.git ",
			want:   ErrInvalidRemote,
		},
		{
			name:   "option injection",
			remote: "--upload-pack=example",
			want:   ErrInvalidRemote,
		},
		{
			name:   "embedded newline",
			remote: "repository\nname",
			want:   ErrInvalidRemote,
		},
		{
			name:   "embedded carriage return",
			remote: "repository\rname",
			want:   ErrInvalidRemote,
		},
		{
			name:   "embedded tab",
			remote: "repository\tname",
			want:   ErrInvalidRemote,
		},
		{
			name:   "null byte",
			remote: "repository\x00name",
			want:   ErrInvalidRemote,
		},
		{
			name:   "delete control character",
			remote: "repository\x7fname",
			want:   ErrInvalidRemote,
		},
		{
			name:   "unsupported protocol",
			remote: "unsupported://example.com/repository.git",
			want:   ErrUnsupportedRemoteProtocol,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			local := newTestRepository(t)

			empty, err := local.IsRemoteEmpty(
				context.Background(),
				tt.remote,
			)

			if !errors.Is(err, tt.want) {
				t.Fatalf("expected error %v, got %v", tt.want, err)
			}

			if empty {
				t.Fatal("an invalid remote must not be considered empty")
			}
		})
	}
}

func TestRepositoryIsRemoteEmptyRejectsInvalidWorkingDirectory(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()

	local := NewRepository(
		filepath.Join(t.TempDir(), "missing"),
	)

	remote := newTestRepository(t)

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)

	if err == nil {
		t.Fatal("expected an error for an invalid working directory")
	}

	if empty {
		t.Fatal("a failed transport setup must not indicate emptiness")
	}
}

func TestRepositoryIsRemoteEmptyUsesDefaultFetchTimeout(
	t *testing.T,
) {
	t.Parallel()

	ctx := context.Background()

	local := newTestRepository(t)
	remote := newTestRepository(t)

	local.fetchTimeout = 0

	empty, err := local.IsRemoteEmpty(ctx, remote.directory)
	if err != nil {
		t.Fatalf("unable to inspect with default timeout: %v", err)
	}

	if !empty {
		t.Fatal("expected an empty remote repository")
	}
}
