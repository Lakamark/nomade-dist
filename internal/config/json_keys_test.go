package config_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
)

func TestDecodeRejectsDuplicateRootProperties(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			}
		},
		"packages": {
			"clock": {
				"prefix": "packages/clock",
				"remote": "https://example.com/clock.git",
				"branch": "main"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, config.ErrDuplicateJSONKey) {
		t.Fatalf("expected ErrDuplicateJSONKey, got %v", err)
	}

	if !strings.Contains(err.Error(), `"packages"`) {
		t.Fatalf("expected duplicate key in error, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}
}

func TestDecodeRejectsDuplicatePackageProperties(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		property   string
		definition string
	}{
		{
			name:     "duplicate prefix",
			property: "prefix",
			definition: `{
				"prefix": "packages/core",
				"prefix": "packages/other",
				"remote": "https://example.com/core.git",
				"branch": "main"
			}`,
		},
		{
			name:     "duplicate remote",
			property: "remote",
			definition: `{
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"remote": "https://example.com/other.git",
				"branch": "main"
			}`,
		},
		{
			name:     "duplicate branch",
			property: "branch",
			definition: `{
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main",
				"branch": "develop"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := `{"packages":{"core":` + tt.definition + `}}`

			configuration, err := config.Decode(
				strings.NewReader(input),
			)

			if !errors.Is(err, config.ErrDuplicateJSONKey) {
				t.Fatalf("expected ErrDuplicateJSONKey, got %v", err)
			}

			if !strings.Contains(err.Error(), `"`+tt.property+`"`) {
				t.Fatalf("expected duplicate property in error, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeAcceptsMultiplePackagesWithSharedPropertyNames(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			},
			"clock": {
				"prefix": "packages/clock",
				"remote": "https://example.com/clock.git",
				"branch": "develop"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	tests := []struct {
		name   string
		prefix string
		remote string
		branch string
	}{
		{
			name:   "core",
			prefix: "packages/core",
			remote: "https://example.com/core.git",
			branch: "main",
		},
		{
			name:   "clock",
			prefix: "packages/clock",
			remote: "https://example.com/clock.git",
			branch: "develop",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pkg, err := configuration.Package(tt.name)
			if err != nil {
				t.Fatalf("unexpected package lookup error: %v", err)
			}

			if pkg.Prefix() != tt.prefix {
				t.Fatalf("expected prefix %q, got %q", tt.prefix, pkg.Prefix())
			}

			if pkg.Remote() != tt.remote {
				t.Fatalf("expected remote %q, got %q", tt.remote, pkg.Remote())
			}

			if pkg.Branch() != tt.branch {
				t.Fatalf("expected branch %q, got %q", tt.branch, pkg.Branch())
			}
		})
	}
}

func TestDecodeRejectsDuplicateUnicodeEscapedKeys(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			},
			"c\u006fre": {
				"prefix": "packages/other",
				"remote": "https://example.com/other.git",
				"branch": "develop"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, config.ErrDuplicateJSONKey) {
		t.Fatalf("expected ErrDuplicateJSONKey, got %v", err)
	}

	if !strings.Contains(err.Error(), `"core"`) {
		t.Fatalf("expected decoded duplicate key in error, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}
}

func TestDecodeRejectsIncorrectPropertyCase(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		property string
		invalid  string
	}{
		{"uppercase packages", "packages", "PACKAGES"},
		{"capitalized packages", "packages", "Packages"},
		{"capitalized prefix", "prefix", "Prefix"},
		{"uppercase remote", "remote", "REMOTE"},
		{"capitalized branch", "branch", "Branch"},
		{"mixed case branch", "branch", "bRaNcH"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := strings.Replace(
				validConfigurationJSON,
				`"`+tt.property+`"`,
				`"`+tt.invalid+`"`,
				1,
			)

			configuration, err := config.Decode(
				strings.NewReader(input),
			)

			if !errors.Is(err, config.ErrInvalidPropertyCase) {
				t.Fatalf("expected ErrInvalidPropertyCase, got %v", err)
			}

			if !strings.Contains(err.Error(), `"`+tt.invalid+`"`) {
				t.Fatalf("expected invalid property in error, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeRejectsDuplicatePackageNames(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			},
			"core": {
				"prefix": "packages/other",
				"remote": "https://example.com/other.git",
				"branch": "develop"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, config.ErrDuplicateJSONKey) {
		t.Fatalf("expected ErrDuplicateJSONKey, got %v", err)
	}

	if !strings.Contains(err.Error(), `"core"`) {
		t.Fatalf("expected duplicate key in error, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}
}
