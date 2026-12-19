package git

import (
	"context"
	"path/filepath"
	"testing"
)

func TestRepositoryFetchBranchRespectsRewrittenTransportRestrictions(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	url := "https://example.invalid/core.git"

	_, err := local.Run(
		ctx,
		"config",
		"--local",
		"url."+filepath.ToSlash(remote.directory)+".insteadOf",
		url,
	)
	if err != nil {
		t.Fatalf("unable to configure URL rewrite: %v", err)
	}

	_, err = local.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"never",
	)
	if err != nil {
		t.Fatalf("unable to restrict file transport: %v", err)
	}

	commit, err := local.FetchBranch(ctx, url, "main")

	assertTransportDenied(t, commit, err, "file")
}

func TestRepositoryFetchBranchRespectsInheritedProtocolRestrictions(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	_, err := local.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"always",
	)
	if err != nil {
		t.Fatalf("unable to configure file transport: %v", err)
	}

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	assertTransportDenied(t, commit, err, "file")
}

func TestRepositoryFetchBranchRespectsRepositoryProtocolRestrictions(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:ssh:file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	_, err := local.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"never",
	)
	if err != nil {
		t.Fatalf("unable to restrict file transport: %v", err)
	}

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	assertTransportDenied(t, commit, err, "file")
}

func TestRepositoryFetchBranchRespectsDefaultProtocolRestrictions(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:ssh:file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	_, err := local.Run(
		ctx,
		"config",
		"--local",
		"protocol.allow",
		"never",
	)
	if err != nil {
		t.Fatalf("unable to configure default transport policy: %v", err)
	}

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	assertTransportDenied(t, commit, err, "file")
}

func TestRepositoryFetchBranchRespectsExplicitProtocolPermission(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:ssh:file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	expected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve remote commit: %v", err)
	}

	local := newTestRepository(t)

	_, err = local.Run(
		ctx,
		"config",
		"--local",
		"protocol.allow",
		"never",
	)
	if err != nil {
		t.Fatalf("unable to configure default transport policy: %v", err)
	}

	_, err = local.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"always",
	)
	if err != nil {
		t.Fatalf("unable to configure file transport policy: %v", err)
	}

	actual, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unexpected fetch error: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchRespectsRestrictedUserProtocols(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:ssh:file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "0")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	_, err := local.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"user",
	)
	if err != nil {
		t.Fatalf("unable to configure file transport policy: %v", err)
	}

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	assertTransportDenied(t, commit, err, "file")
}

func TestRepositoryFetchBranchRejectsUnknownProtocolPolicies(
	t *testing.T,
) {
	isolateGitConfig(t)

	t.Setenv("GIT_ALLOW_PROTOCOL", "https:ssh:file")
	t.Setenv("GIT_PROTOCOL_FROM_USER", "1")

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	_, err := local.Run(
		ctx,
		"config",
		"--local",
		"protocol.allow",
		"always",
	)
	if err != nil {
		t.Fatalf("unable to configure default transport policy: %v", err)
	}

	_, err = local.Run(
		ctx,
		"config",
		"--local",
		"protocol.file.allow",
		"invalid",
	)
	if err != nil {
		t.Fatalf("unable to configure invalid transport policy: %v", err)
	}

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)

	assertTransportDenied(t, commit, err, "file")
}
