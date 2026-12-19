package config_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

func TestDecodePreservesPackageValidationErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		definition string
		expected   error
	}{
		{
			name: "missing prefix",
			definition: `{
				"remote": "https://github.com/Lakamark/nomad-relay-core.git",
				"branch": "main"
			}`,
			expected: distribution.ErrEmptyPackagePrefix,
		},
		{
			name: "invalid prefix",
			definition: `{
				"prefix": "packages/../core",
				"remote": "https://github.com/Lakamark/nomad-relay-core.git",
				"branch": "main"
			}`,
			expected: distribution.ErrInvalidPackagePrefix,
		},
		{
			name: "missing remote",
			definition: `{
				"prefix": "packages/core",
				"branch": "main"
			}`,
			expected: distribution.ErrEmptyPackageRemote,
		},
		{
			name: "missing branch",
			definition: `{
				"prefix": "packages/core",
				"remote": "https://github.com/Lakamark/nomad-relay-core.git"
			}`,
			expected: distribution.ErrEmptyPackageBranch,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := `{"packages":{"core":` + tt.definition + `}}`

			configuration, err := config.Decode(
				strings.NewReader(input),
			)

			if !errors.Is(err, tt.expected) {
				t.Fatalf("expected %v, got %v", tt.expected, err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeIncludesPackageNameInValidationError(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://github.com/Lakamark/nomad-relay-core.git"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, distribution.ErrEmptyPackageBranch) {
		t.Fatalf("expected ErrEmptyPackageBranch, got %v", err)
	}

	if !strings.Contains(err.Error(), `package "core"`) {
		t.Fatalf("expected package name in error, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}
}

func TestDecodeValidatesPackagesInLexicographicalOrder(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{
			name: "reverse order",
			input: `{
				"packages": {
					"weather": {},
					"core": {},
					"clock": {}
				}
			}`,
		},
		{
			name: "mixed order",
			input: `{
				"packages": {
					"core": {},
					"clock": {},
					"weather": {}
				}
			}`,
		},
		{
			name: "alphabetical order",
			input: `{
				"packages": {
					"clock": {},
					"core": {},
					"weather": {}
				}
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configuration, err := config.Decode(
				strings.NewReader(tt.input),
			)

			if !errors.Is(err, distribution.ErrEmptyPackagePrefix) {
				t.Fatalf("expected ErrEmptyPackagePrefix, got %v", err)
			}

			if !strings.Contains(err.Error(), `package "clock"`) {
				t.Fatalf("expected clock to be validated first, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeReportsFirstInvalidPackageInLexicographicalOrder(
	t *testing.T,
) {
	t.Parallel()

	const input = `{
		"packages": {
			"weather": {},
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git"
			},
			"clock": {
				"prefix": "packages/clock",
				"remote": "https://example.com/clock.git",
				"branch": "main"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, distribution.ErrEmptyPackageBranch) {
		t.Fatalf("expected ErrEmptyPackageBranch, got %v", err)
	}

	if !strings.Contains(err.Error(), `package "core"`) {
		t.Fatalf("expected core validation error, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}
}

func TestDecodeRejectsEmptyPackageNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		identifier string
	}{
		{"empty string", ""},
		{"spaces only", "   "},
		{"tabs only", "\t\t"},
		{"mixed whitespace", " \t\n\r "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := configurationWithPackageName(t, tt.identifier)

			configuration, err := config.Decode(
				strings.NewReader(input),
			)

			if !errors.Is(err, config.ErrEmptyPackageName) {
				t.Fatalf("expected ErrEmptyPackageName, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeRejectsInvalidPackageNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		identifier string
	}{
		{"uppercase letter", "Core"},
		{"uppercase identifier", "CORE"},
		{"mixed case", "userProfile"},
		{"leading digit", "2core"},
		{"numeric identifier", "123"},
		{"leading hyphen", "-core"},
		{"trailing hyphen", "core-"},
		{"consecutive hyphens", "user--profile"},
		{"underscore", "user_profile"},
		{"internal space", "user profile"},
		{"leading space", " core"},
		{"trailing space", "core "},
		{"dot", "nomadrelay.core"},
		{"forward slash", "vendor/core"},
		{"backslash", `vendor\core`},
		{"parent traversal", "../core"},
		{"colon", "vendor:core"},
		{"at sign", "@core"},
		{"accented characters", "météo"},
		{"Japanese characters", "時計"},
		{"null byte", "co\x00re"},
		{"line feed", "co\nre"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := configurationWithPackageName(t, tt.identifier)

			configuration, err := config.Decode(
				strings.NewReader(input),
			)

			if !errors.Is(err, config.ErrInvalidPackageName) {
				t.Fatalf("expected ErrInvalidPackageName, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeAcceptsValidPackageNames(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		identifier string
	}{
		{"single letter", "a"},
		{"simple name", "core"},
		{"another simple name", "clock"},
		{"trailing digit", "module2"},
		{"multiple digits", "module123"},
		{"embedded digit", "a2b"},
		{"hyphenated name", "user-profile"},
		{"multiple segments", "http-client-factory"},
		{"version suffix", "api-v2"},
		{"numeric segment", "php-8"},
		{"multiple numeric segments", "php-8-5"},
		{"mixed segments", "http2-client-v3"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := configurationWithPackageName(t, tt.identifier)

			configuration, err := config.Decode(
				strings.NewReader(input),
			)
			if err != nil {
				t.Fatalf("unexpected configuration error: %v", err)
			}

			pkg, err := configuration.Package(tt.identifier)
			if err != nil {
				t.Fatalf("unexpected package lookup error: %v", err)
			}

			if pkg.Prefix() != "packages/core" {
				t.Fatalf("unexpected package prefix: %q", pkg.Prefix())
			}
		})
	}
}

// configurationWithPackageName builds a JSON configuration
// containing a single package with the given identifier.
func configurationWithPackageName(
	t testing.TB,
	name string,
) string {
	t.Helper()

	identifier, err := json.Marshal(name)
	if err != nil {
		t.Fatalf("unable to encode package name: %v", err)
	}

	return `{
		"packages": {
			` + string(identifier) + `: {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			}
		}
	}`
}
