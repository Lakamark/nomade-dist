package config_test

import (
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
