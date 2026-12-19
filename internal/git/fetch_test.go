package git

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestRepositoryFetchBranchReturnsRemoteCommit(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial commit")

	_, err := remote.Run(ctx, "switch", "-c", "distribution")
	if err != nil {
		t.Fatalf("unable to create distribution branch: %v", err)
	}

	stageTestFile(t, remote, "README.md", "NomadRelay Core\n")
	createTestCommit(t, remote, "Distribution commit")

	expected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve remote commit: %v", err)
	}

	_, err = remote.Run(ctx, "switch", "main")
	if err != nil {
		t.Fatalf("unable to switch to main branch: %v", err)
	}

	local := newTestRepository(t)

	actual, err := local.FetchBranch(
		ctx,
		remote.directory,
		"distribution",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchRemovesTemporaryReferenceAfterSuccess(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial commit")

	local := newTestRepository(t)

	_, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	references, err := local.Run(
		ctx,
		"for-each-ref",
		"--format=%(refname)",
		"refs/nomadrelay/fetch/",
	)
	if err != nil {
		t.Fatalf("unable to list temporary references: %v", err)
	}

	if references != "" {
		t.Fatalf("expected no temporary references, got %q", references)
	}
}

func TestRepositoryFetchBranchLeavesNoTemporaryReferencesAfterFailure(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial commit")

	local := newTestRepository(t)

	commit, err := local.FetchBranch(
		ctx,
		remote.directory,
		"missing-branch",
	)

	if err == nil {
		t.Fatal("expected fetch to fail for a missing branch")
	}

	if commit != "" {
		t.Fatalf("expected an empty commit, got %q", commit)
	}

	references, err := local.Run(
		ctx,
		"for-each-ref",
		"--format=%(refname)",
		"refs/nomadrelay/fetch/",
	)
	if err != nil {
		t.Fatalf("unable to list temporary references: %v", err)
	}

	if references != "" {
		t.Fatalf("expected no temporary references, got %q", references)
	}
}

func TestRepositoryFetchBranchPreservesUnrelatedTemporaryReferences(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)
	createTestCommit(t, local, "Local commit")

	expected, err := local.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve local commit: %v", err)
	}

	reference := "refs/nomadrelay/fetch/existing-operation"

	_, err = local.Run(
		ctx,
		"update-ref",
		reference,
		expected,
	)
	if err != nil {
		t.Fatalf("unable to create existing reference: %v", err)
	}

	_, err = local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	actual, err := local.ResolveCommit(ctx, reference)
	if err != nil {
		t.Fatalf("unable to resolve existing reference: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchPreservesExistingFetchHead(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial remote commit")

	local := newTestRepository(t)

	_, err := local.Run(
		ctx,
		"fetch",
		"--no-tags",
		"--",
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to initialize FETCH_HEAD: %v", err)
	}

	path := filepath.Join(local.directory, ".git", "FETCH_HEAD")

	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unable to read initial FETCH_HEAD: %v", err)
	}

	if len(expected) == 0 {
		t.Fatal("expected a non-empty FETCH_HEAD")
	}

	createTestCommit(t, remote, "Second remote commit")

	_, err = local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("unable to read FETCH_HEAD after fetch: %v", err)
	}

	if !bytes.Equal(expected, actual) {
		t.Fatalf(
			"expected FETCH_HEAD to remain unchanged, got %q instead of %q",
			actual,
			expected,
		)
	}
}

func TestRepositoryFetchBranchPreservesCurrentBranch(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)
	createTestCommit(t, local, "Initial local commit")

	_, err := local.Run(ctx, "switch", "-c", "feature/local-work")
	if err != nil {
		t.Fatalf("unable to create local branch: %v", err)
	}

	createTestCommit(t, local, "Local work")

	expected, err := local.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve local HEAD: %v", err)
	}

	_, err = local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	branch, err := local.Run(ctx, "symbolic-ref", "HEAD")
	if err != nil {
		t.Fatalf("unable to resolve current branch: %v", err)
	}

	if branch != "refs/heads/feature/local-work" {
		t.Fatalf("unexpected current branch: %q", branch)
	}

	actual, err := local.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve HEAD after fetch: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected HEAD %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchPreservesLocalChanges(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	stageTestFile(t, remote, "README.md", "Remote content\n")
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)
	stageTestFile(t, local, "README.md", "Original content\n")
	createTestCommit(t, local, "Initial local commit")

	stageTestFile(t, local, "README.md", "Staged content\n")

	trackedPath := filepath.Join(local.directory, "README.md")
	untrackedPath := filepath.Join(local.directory, "untracked.txt")

	err := os.WriteFile(
		trackedPath,
		[]byte("Unstaged content\n"),
		0644,
	)
	if err != nil {
		t.Fatalf("unable to modify tracked file: %v", err)
	}

	err = os.WriteFile(
		untrackedPath,
		[]byte("Untracked content\n"),
		0644,
	)
	if err != nil {
		t.Fatalf("unable to create untracked file: %v", err)
	}

	expectedStatus, err := local.Run(ctx, "status", "--porcelain")
	if err != nil {
		t.Fatalf("unable to read initial status: %v", err)
	}

	expectedIndex, err := local.Run(ctx, "write-tree")
	if err != nil {
		t.Fatalf("unable to resolve initial index tree: %v", err)
	}

	_, err = local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	actualStatus, err := local.Run(ctx, "status", "--porcelain")
	if err != nil {
		t.Fatalf("unable to read status after fetch: %v", err)
	}

	if actualStatus != expectedStatus {
		t.Errorf(
			"expected status %q, got %q",
			expectedStatus,
			actualStatus,
		)
	}

	actualIndex, err := local.Run(ctx, "write-tree")
	if err != nil {
		t.Fatalf("unable to resolve index tree after fetch: %v", err)
	}

	if actualIndex != expectedIndex {
		t.Errorf("expected index tree %q, got %q", expectedIndex, actualIndex)
	}

	tracked, err := os.ReadFile(trackedPath)
	if err != nil {
		t.Fatalf("unable to read tracked file: %v", err)
	}

	if string(tracked) != "Unstaged content\n" {
		t.Errorf("unexpected tracked file contents: %q", tracked)
	}

	untracked, err := os.ReadFile(untrackedPath)
	if err != nil {
		t.Fatalf("unable to read untracked file: %v", err)
	}

	if string(untracked) != "Untracked content\n" {
		t.Errorf("unexpected untracked file contents: %q", untracked)
	}
}

func TestRepositoryFetchBranchDoesNotImportRemoteTags(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	_, err := remote.Run(ctx, "tag", "v1.0.0")
	if err != nil {
		t.Fatalf("unable to create remote tag: %v", err)
	}

	local := newTestRepository(t)

	_, err = local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	tags, err := local.Run(ctx, "tag", "--list")
	if err != nil {
		t.Fatalf("unable to list local tags: %v", err)
	}

	if tags != "" {
		t.Fatalf("expected no local tags, got %q", tags)
	}
}

func TestRepositoryFetchBranchPreservesExistingLocalTags(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	_, err := remote.Run(ctx, "tag", "v1.0.0")
	if err != nil {
		t.Fatalf("unable to create remote tag: %v", err)
	}

	local := newTestRepository(t)
	createTestCommit(t, local, "Local commit")

	_, err = local.Run(ctx, "tag", "v1.0.0")
	if err != nil {
		t.Fatalf("unable to create local tag: %v", err)
	}

	expected, err := local.ResolveCommit(ctx, "refs/tags/v1.0.0")
	if err != nil {
		t.Fatalf("unable to resolve local tag: %v", err)
	}

	_, err = local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	actual, err := local.ResolveCommit(ctx, "refs/tags/v1.0.0")
	if err != nil {
		t.Fatalf("unable to resolve local tag after fetch: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected local tag to point to %q, got %q", expected, actual)
	}
}

func TestRepositoryFetchBranchDoesNotConfigurePermanentRemote(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Remote commit")

	local := newTestRepository(t)

	_, err := local.FetchBranch(
		ctx,
		remote.directory,
		"main",
	)
	if err != nil {
		t.Fatalf("unable to fetch remote branch: %v", err)
	}

	remotes, err := local.Run(ctx, "remote")
	if err != nil {
		t.Fatalf("unable to list configured remotes: %v", err)
	}

	if remotes != "" {
		t.Fatalf("expected no configured remotes, got %q", remotes)
	}
}

func TestRepositoryFetchBranchRejectsEmptyRemote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{
			name:   "empty string",
			remote: "",
		},
		{
			name:   "spaces only",
			remote: "   ",
		},
		{
			name:   "tabs only",
			remote: "\t\t",
		},
		{
			name:   "mixed whitespace",
			remote: " \t\n ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repository := newTestRepository(t)

			commit, err := repository.FetchBranch(
				context.Background(),
				tt.remote,
				"main",
			)

			if !errors.Is(err, ErrEmptyRemote) {
				t.Fatalf("expected ErrEmptyRemote, got %v", err)
			}

			if commit != "" {
				t.Fatalf("expected an empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryFetchBranchRejectsEmptyBranch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		branch string
	}{
		{
			name:   "empty string",
			branch: "",
		},
		{
			name:   "spaces only",
			branch: "   ",
		},
		{
			name:   "tabs only",
			branch: "\t\t",
		},
		{
			name:   "mixed whitespace",
			branch: " \t\n ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			remote := newTestRepository(t)
			createTestCommit(t, remote, "Remote commit")

			local := newTestRepository(t)

			commit, err := local.FetchBranch(
				context.Background(),
				remote.directory,
				tt.branch,
			)

			if !errors.Is(err, ErrEmptyBranch) {
				t.Fatalf("expected ErrEmptyBranch, got %v", err)
			}

			if commit != "" {
				t.Fatalf("expected an empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryFetchBranchRejectsNullBytesInRemote(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{
			name:   "leading null byte",
			remote: "\x00repository",
		},
		{
			name:   "embedded null byte",
			remote: "remote\x00repository",
		},
		{
			name:   "trailing null byte",
			remote: "repository\x00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repository := newTestRepository(t)

			commit, err := repository.FetchBranch(
				context.Background(),
				tt.remote,
				"main",
			)

			if !errors.Is(err, ErrInvalidRemote) {
				t.Fatalf("expected ErrInvalidRemote, got %v", err)
			}

			if commit != "" {
				t.Fatalf("expected an empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryFetchBranchRejectsNullBytesInBranch(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		branch string
	}{
		{
			name:   "leading null byte",
			branch: "\x00main",
		},
		{
			name:   "embedded null byte",
			branch: "ma\x00in",
		},
		{
			name:   "trailing null byte",
			branch: "main\x00",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			remote := newTestRepository(t)
			createTestCommit(t, remote, "Remote commit")

			local := newTestRepository(t)

			commit, err := local.FetchBranch(
				context.Background(),
				remote.directory,
				tt.branch,
			)

			if !errors.Is(err, ErrInvalidBranch) {
				t.Fatalf("expected ErrInvalidBranch, got %v", err)
			}

			if commit != "" {
				t.Fatalf("expected an empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryFetchBranchRejectsOptionLikeRemotes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{
			name:   "single dash",
			remote: "-",
		},
		{
			name:   "double dash",
			remote: "--",
		},
		{
			name:   "short option",
			remote: "-v",
		},
		{
			name:   "long option",
			remote: "--verbose",
		},
		{
			name:   "leading dash",
			remote: "-repository",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repository := newTestRepository(t)

			commit, err := repository.FetchBranch(
				context.Background(),
				tt.remote,
				"main",
			)

			if !errors.Is(err, ErrInvalidRemote) {
				t.Fatalf("expected ErrInvalidRemote, got %v", err)
			}

			if commit != "" {
				t.Fatalf("expected an empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryFetchBranchRejectsInvalidBranchNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		branch string
	}{
		{"single dot", "."},
		{"double dot", ".."},
		{"parent traversal", "../main"},
		{"embedded double dot", "release..core"},
		{"leading slash", "/main"},
		{"trailing slash", "main/"},
		{"consecutive slashes", "release//core"},
		{"space", "release core"},
		{"colon", "main:other"},
		{"asterisk", "release/*"},
		{"question mark", "release?"},
		{"opening bracket", "release[1]"},
		{"backslash", "release\\core"},
		{"tilde", "main~1"},
		{"caret", "main^"},
		{"reflog syntax", "main@{1}"},
		{"hidden component", "feature/.hidden"},
		{"lock suffix", "main.lock"},
		{"trailing dot", "main."},
		{"single dash", "-"},
		{"double dash", "--"},
		{"leading dash", "-main"},
		{"option-like branch", "--verbose"},
		{"full branch reference", "refs/heads/main"},
		{"full tag reference", "refs/tags/v1.0.0"},
		{"remote tracking reference", "refs/remotes/origin/main"},
		{"custom reference", "refs/nomadrelay/fetch/example"},
		{"nested full reference", "refs/heads/feature/example"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			repository := newTestRepository(t)

			commit, err := repository.FetchBranch(
				context.Background(),
				repository.directory,
				tt.branch,
			)

			if !errors.Is(err, ErrInvalidBranch) {
				t.Fatalf("expected ErrInvalidBranch, got %v", err)
			}

			if commit != "" {
				t.Fatalf("expected an empty commit, got %q", commit)
			}
		})
	}
}

func TestRepositoryFetchBranchSupportsNestedBranchNames(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	remote := newTestRepository(t)
	createTestCommit(t, remote, "Initial commit")

	branch := "feature/distribution/core"

	_, err := remote.Run(ctx, "switch", "-c", branch)
	if err != nil {
		t.Fatalf("unable to create nested branch: %v", err)
	}

	stageTestFile(t, remote, "README.md", "Nested branch content\n")
	createTestCommit(t, remote, "Update nested branch")

	expected, err := remote.Head(ctx)
	if err != nil {
		t.Fatalf("unable to resolve nested branch: %v", err)
	}

	_, err = remote.Run(ctx, "switch", "main")
	if err != nil {
		t.Fatalf("unable to switch to main branch: %v", err)
	}

	local := newTestRepository(t)

	actual, err := local.FetchBranch(
		ctx,
		remote.directory,
		branch,
	)
	if err != nil {
		t.Fatalf("unable to fetch nested branch: %v", err)
	}

	if actual != expected {
		t.Fatalf("expected commit %q, got %q", expected, actual)
	}
}

func TestValidateRemoteRejectsSurroundingWhitespace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{"leading space", " repository"},
		{"trailing space", "repository "},
		{"leading tab", "\trepository"},
		{"trailing tab", "repository\t"},
		{"surrounding spaces", " repository "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateRemote(tt.remote)

			if !errors.Is(err, ErrInvalidRemote) {
				t.Fatalf("expected ErrInvalidRemote, got %v", err)
			}
		})
	}
}

func TestValidateRemoteRejectsControlCharacters(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{"null byte", "repo\x00sitory"},
		{"start of heading", "repo\x01sitory"},
		{"horizontal tab", "repo\tsitory"},
		{"line feed", "repo\nsitory"},
		{"vertical tab", "repo\vsitory"},
		{"form feed", "repo\fsitory"},
		{"carriage return", "repo\rsitory"},
		{"mixed line endings", "repo\r\nsitory"},
		{"escape", "repo\x1bsitory"},
		{"unit separator", "repo\x1fsitory"},
		{"delete", "repo\x7fsitory"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateRemote(tt.remote)

			if !errors.Is(err, ErrInvalidRemote) {
				t.Fatalf("expected ErrInvalidRemote, got %v", err)
			}
		})
	}
}

func TestValidateRemoteAcceptsValidRemotes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{"relative path", "../nomad-relay-core"},
		{"current directory", "."},
		{"Linux absolute path", "/home/user/repositories/core"},
		{"Windows absolute path", `E:\Lab\nomad-relay-core`},
		{"Windows forward slashes", "E:/Lab/nomad-relay-core"},
		{"internal spaces", "My Repository"},
		{"Windows path with spaces", `C:\My Projects\core`},
		{"Linux path with spaces", "/home/user/My Projects/core"},
		{"Unicode path", "/home/québec/dépôts/core"},
		{"HTTPS URL", "https://github.com/Lakamark/nomad-relay-core.git"},
		{"SSH URL", "ssh://git@github.com/Lakamark/nomad-relay-core.git"},
		{"SCP-like URL", "git@github.com:Lakamark/nomad-relay-core.git"},
		{"file URL", "file:///home/user/repositories/core"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if err := validateRemote(tt.remote); err != nil {
				t.Fatalf(
					"expected valid remote %q, got %v",
					tt.remote,
					err,
				)
			}
		})
	}
}

func TestValidateRemoteRejectsUnsupportedProtocols(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		remote string
	}{
		{"HTTP", "http://example.invalid/repository.git"},
		{"Git", "git://example.invalid/repository.git"},
		{"FTP", "ftp://example.invalid/repository.git"},
		{"FTPS", "ftps://example.invalid/repository.git"},
		{"unknown protocol", "custom://example.invalid/repository.git"},
		{"uppercase HTTP", "HTTP://example.invalid/repository.git"},
		{"mixed case HTTP", "HtTp://example.invalid/repository.git"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := validateRemote(tt.remote)

			if !errors.Is(err, ErrUnsupportedRemoteProtocol) {
				t.Fatalf(
					"expected ErrUnsupportedRemoteProtocol, got %v",
					err,
				)
			}
		})
	}
}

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
