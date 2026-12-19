package config_test

import (
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

const validConfigurationJSON = `{
	"packages": {
		"core": {
			"prefix": "packages/core",
			"remote": "https://github.com/Lakamark/nomad-relay-core.git",
			"branch": "main"
		}
	}
}`

func TestDecodeAcceptsValidConfiguration(t *testing.T) {
	t.Parallel()

	configuration, err := config.Decode(strings.NewReader(validConfigurationJSON))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	if configuration == nil {
		t.Fatal("expected a configuration")
	}
}

func TestConfigPackageReturnsConfiguredPackage(t *testing.T) {
	t.Parallel()

	configuration, err := config.Decode(strings.NewReader(validConfigurationJSON))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	pkg, err := configuration.Package("core")
	if err != nil {
		t.Fatalf("unexpected package lookup error: %v", err)
	}

	if pkg.Prefix() != "packages/core" {
		t.Fatalf("unexpected package prefix: %q", pkg.Prefix())
	}

	if pkg.Remote() != "https://github.com/Lakamark/nomad-relay-core.git" {
		t.Fatalf("unexpected package remote: %q", pkg.Remote())
	}

	if pkg.Branch() != "main" {
		t.Fatalf("unexpected package branch: %q", pkg.Branch())
	}
}

func TestConfigPackageRejectsUnknownPackage(t *testing.T) {
	t.Parallel()

	configuration, err := config.Decode(strings.NewReader(validConfigurationJSON))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	pkg, err := configuration.Package("unknown")

	if !errors.Is(err, config.ErrPackageNotFound) {
		t.Fatalf("expected ErrPackageNotFound, got %v", err)
	}

	if pkg != (distribution.Package{}) {
		t.Fatalf("expected zero-value package, got %+v", pkg)
	}
}

func TestDecodePreservesJSONSyntaxError(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://github.com/Lakamark/nomad-relay-core.git",
				"branch": "main",
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if err == nil {
		t.Fatal("expected JSON syntax error")
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	var syntaxError *json.SyntaxError

	if !errors.As(err, &syntaxError) {
		t.Fatalf("expected *json.SyntaxError, got %T: %v", err, err)
	}
}

func TestDecodeRejectsUnknownProperties(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{
			name: "unknown root property",
			input: `{
				"packages": {
					"core": {
						"prefix": "packages/core",
						"remote": "https://github.com/Lakamark/nomad-relay-core.git",
						"branch": "main"
					}
				},
				"unknown": true
			}`,
		},
		{
			name: "unknown package property",
			input: `{
				"packages": {
					"core": {
						"prefix": "packages/core",
						"remote": "https://github.com/Lakamark/nomad-relay-core.git",
						"branch": "main",
						"unknown": true
					}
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

			if err == nil {
				t.Fatal("expected unknown property error")
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeRejectsMultipleJSONValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		trailing string
	}{
		{name: "second object", trailing: `{}`},
		{name: "second configuration", trailing: validConfigurationJSON},
		{name: "array", trailing: `[]`},
		{name: "string", trailing: `"unexpected"`},
		{name: "number", trailing: `42`},
		{name: "boolean", trailing: `true`},
		{name: "null", trailing: `null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := validConfigurationJSON + "\n" + tt.trailing

			configuration, err := config.Decode(
				strings.NewReader(input),
			)

			if !errors.Is(err, config.ErrMultipleJSONValues) {
				t.Fatalf("expected ErrMultipleJSONValues, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodePreservesTrailingJSONSyntaxError(t *testing.T) {
	t.Parallel()

	input := validConfigurationJSON + "\nunexpected"

	configuration, err := config.Decode(strings.NewReader(input))

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	var syntaxError *json.SyntaxError

	if !errors.As(err, &syntaxError) {
		t.Fatalf("expected *json.SyntaxError, got %T: %v", err, err)
	}
}

func TestDecodeAcceptsTrailingWhitespace(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		trailing string
	}{
		{name: "space", trailing: " "},
		{name: "multiple spaces", trailing: "   "},
		{name: "horizontal tab", trailing: "\t"},
		{name: "line feed", trailing: "\n"},
		{name: "carriage return", trailing: "\r"},
		{name: "Windows line ending", trailing: "\r\n"},
		{name: "multiple line endings", trailing: "\n\n"},
		{name: "mixed whitespace", trailing: " \t\r\n "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := validConfigurationJSON + tt.trailing

			configuration, err := config.Decode(
				strings.NewReader(input),
			)
			if err != nil {
				t.Fatalf("unexpected configuration error: %v", err)
			}

			if configuration == nil {
				t.Fatal("expected a configuration")
			}
		})
	}
}

func TestDecodeRejectsEmptyConfiguration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "empty string", input: ""},
		{name: "spaces only", input: "   "},
		{name: "tabs only", input: "\t\t"},
		{name: "line feeds only", input: "\n\n"},
		{name: "Windows line endings", input: "\r\n\r\n"},
		{name: "mixed whitespace", input: " \t\r\n "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configuration, err := config.Decode(
				strings.NewReader(tt.input),
			)

			if !errors.Is(err, config.ErrEmptyConfiguration) {
				t.Fatalf("expected ErrEmptyConfiguration, got %v", err)
			}

			if !errors.Is(err, io.EOF) {
				t.Fatalf("expected original io.EOF, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodePreservesUnexpectedEOF(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "incomplete object", input: `{`},
		{name: "missing value", input: `{"packages":`},
		{name: "incomplete packages", input: `{"packages": {`},
		{name: "incomplete package", input: `{"packages":{"core":{`},
		{name: "unterminated string", input: `{"packages":{"core":{"prefix":"packages/core`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configuration, err := config.Decode(
				strings.NewReader(tt.input),
			)

			if !errors.Is(err, io.ErrUnexpectedEOF) {
				t.Fatalf("expected io.ErrUnexpectedEOF, got %v", err)
			}

			if errors.Is(err, config.ErrEmptyConfiguration) {
				t.Fatal("unexpected empty configuration error")
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeRejectsConfigurationWithoutPackages(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "missing packages", input: `{}`},
		{name: "null packages", input: `{"packages": null}`},
		{name: "empty packages", input: `{"packages": {}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configuration, err := config.Decode(
				strings.NewReader(tt.input),
			)

			if !errors.Is(err, config.ErrNoPackages) {
				t.Fatalf("expected ErrNoPackages, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodeRejectsNullConfiguration(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{name: "null", input: `null`},
		{name: "surrounding whitespace", input: " \t\nnull\r\n "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configuration, err := config.Decode(
				strings.NewReader(tt.input),
			)

			if !errors.Is(err, config.ErrNullConfiguration) {
				t.Fatalf("expected ErrNullConfiguration, got %v", err)
			}

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}
		})
	}
}

func TestDecodePreservesJSONTypeErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
	}{
		{"root array", `[]`},
		{"root string", `"configuration"`},
		{"root number", `42`},
		{"root boolean", `true`},

		{"packages array", `{"packages":[]}`},
		{"packages string", `{"packages":"core"}`},
		{"packages number", `{"packages":42}`},
		{"packages boolean", `{"packages":false}`},

		{"package array", `{"packages":{"core":[]}}`},
		{"package string", `{"packages":{"core":"invalid"}}`},
		{"package number", `{"packages":{"core":42}}`},
		{"package boolean", `{"packages":{"core":true}}`},

		{"numeric prefix", `{"packages":{"core":{"prefix":42}}}`},
		{"boolean remote", `{"packages":{"core":{"remote":true}}}`},
		{"array branch", `{"packages":{"core":{"branch":[]}}}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			configuration, err := config.Decode(
				strings.NewReader(tt.input),
			)

			if configuration != nil {
				t.Fatal("expected a nil configuration")
			}

			var typeError *json.UnmarshalTypeError

			if !errors.As(err, &typeError) {
				t.Fatalf(
					"expected *json.UnmarshalTypeError, got %T: %v",
					err,
					err,
				)
			}
		})
	}
}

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
