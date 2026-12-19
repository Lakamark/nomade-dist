package distribution_test

import (
	"errors"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

func TestNewPackageCreatesValidPackage(t *testing.T) {
	t.Parallel()

	const (
		prefix = "packages/core"
		remote = "https://github.com/Lakamark/nomad-relay-core.git"
		branch = "main"
	)

	pkg, err := distribution.NewPackage(prefix, remote, branch)
	if err != nil {
		t.Fatalf("unexpected package creation error: %v", err)
	}

	if pkg.Prefix() != prefix {
		t.Fatalf("expected prefix %q, got %q", prefix, pkg.Prefix())
	}

	if pkg.Remote() != remote {
		t.Fatalf("expected remote %q, got %q", remote, pkg.Remote())
	}

	if pkg.Branch() != branch {
		t.Fatalf("expected branch %q, got %q", branch, pkg.Branch())
	}
}

func TestNewPackageRejectsEmptyProperties(t *testing.T) {
	t.Parallel()

	const (
		prefix = "packages/core"
		remote = "https://github.com/Lakamark/nomad-relay-core.git"
		branch = "main"
	)

	properties := []struct {
		name string
		err  error
	}{
		{name: "prefix", err: distribution.ErrEmptyPackagePrefix},
		{name: "remote", err: distribution.ErrEmptyPackageRemote},
		{name: "branch", err: distribution.ErrEmptyPackageBranch},
	}

	values := []struct {
		name  string
		value string
	}{
		{name: "empty string", value: ""},
		{name: "spaces only", value: "   "},
		{name: "tabs only", value: "\t\t"},
		{name: "mixed whitespace", value: " \t\n\r "},
	}

	for _, property := range properties {
		t.Run(property.name, func(t *testing.T) {
			t.Parallel()

			for _, value := range values {
				t.Run(value.name, func(t *testing.T) {
					t.Parallel()

					p, r, b := prefix, remote, branch

					switch property.name {
					case "prefix":
						p = value.value
					case "remote":
						r = value.value
					case "branch":
						b = value.value
					}

					pkg, err := distribution.NewPackage(p, r, b)

					if !errors.Is(err, property.err) {
						t.Fatalf("expected %v, got %v", property.err, err)
					}

					if pkg != (distribution.Package{}) {
						t.Fatalf("expected zero-value package, got %+v", pkg)
					}
				})
			}
		})
	}
}

func TestNewPackageAcceptsValidPrefixes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		prefix string
	}{
		// Consecutive dots.
		{"embedded dots", "packages/core..legacy"},
		{"leading dots", "packages/..legacy"},
		{"nested directory", "packages/v1..v2/core"},

		// Unicode and spaces.
		{"accented characters", "packages/météo"},
		{"internal space", "packages/user profile"},
		{"multiple spaces", "packages/user  profile"},
		{"mixed case with spaces", "packages/Profil utilisateur"},
		{"Japanese characters", "packages/時計"},
		{"Unicode and nested directories", "modules/Québec/météo"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pkg, err := distribution.NewPackage(
				tt.prefix,
				"https://github.com/Lakamark/nomad-relay-core.git",
				"main",
			)
			if err != nil {
				t.Fatalf("unexpected package creation error: %v", err)
			}

			if pkg.Prefix() != tt.prefix {
				t.Fatalf("expected prefix %q, got %q", tt.prefix, pkg.Prefix())
			}
		})
	}
}

func TestNewPackageRejectsInvalidPrefixes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		prefix string
	}{
		// Repository root.
		{"repository root", "."},

		// Parent directory traversal.
		{"parent directory", ".."},
		{"leading traversal", "../core"},
		{"nested traversal", "packages/../core"},
		{"trailing traversal", "packages/core/.."},
		{"multiple traversals", "../../packages/core"},

		// Backslashes and Windows paths.
		{"Windows separator", `packages\core`},
		{"leading backslash", `\packages\core`},
		{"trailing backslash", `packages\core\`},
		{"mixed separators", `packages/modules\core`},
		{"Windows absolute path", `C:\packages\core`},
		{"UNC path", `\\server\share\core`},
		{"Windows traversal", `packages\..\core`},

		// Windows drive prefixes.
		{"absolute drive path", "C:/packages/core"},
		{"relative drive path", "C:packages/core"},
		{"lowercase drive", "c:/packages/core"},
		{"different drive", "D:/packages/core"},
		{"drive only", "C:"},

		// Malformed relative paths.
		{"absolute path", "/packages/core"},
		{"root slash", "/"},
		{"leading current directory", "./packages/core"},
		{"nested current directory", "packages/./core"},
		{"trailing current directory", "packages/core/."},
		{"double separator", "packages//core"},
		{"multiple separators", "packages///core"},
		{"trailing separator", "packages/core/"},
		{"invalid UTF-8", "packages/\xffcore"},

		// ASCII control characters.
		{"null byte", "packages/\x00core"},
		{"start of heading", "packages/\x01core"},
		{"horizontal tab", "packages/\tcore"},
		{"line feed", "packages/\ncore"},
		{"vertical tab", "packages/\vcore"},
		{"form feed", "packages/\fcore"},
		{"carriage return", "packages/\rcore"},
		{"escape", "packages/\x1bcore"},
		{"unit separator", "packages/\x1fcore"},
		{"delete", "packages/\x7fcore"},

		// Surrounding whitespace.
		{"leading space", " packages/core"},
		{"trailing space", "packages/core "},
		{"surrounding spaces", " packages/core "},
		{"multiple leading spaces", "   packages/core"},
		{"multiple trailing spaces", "packages/core   "},
		{"leading non-breaking space", "\u00a0packages/core"},
		{"trailing non-breaking space", "packages/core\u00a0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pkg, err := distribution.NewPackage(
				tt.prefix,
				"https://github.com/Lakamark/nomad-relay-core.git",
				"main",
			)

			if !errors.Is(err, distribution.ErrInvalidPackagePrefix) {
				t.Fatalf("expected ErrInvalidPackagePrefix, got %v", err)
			}

			if pkg != (distribution.Package{}) {
				t.Fatalf("expected zero-value package, got %+v", pkg)
			}
		})
	}
}
