package git

import (
	"context"
	"errors"
	"testing"
)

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
