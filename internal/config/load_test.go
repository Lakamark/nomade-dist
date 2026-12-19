package config_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

func TestLoadReadsConfigurationFile(t *testing.T) {
	t.Parallel()

	path := writeConfigurationFile(t, validConfigurationJSON)

	configuration, err := config.Load(path)
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	if configuration == nil {
		t.Fatal("expected a configuration")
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

func TestLoadPreservesFileNotFoundError(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "missing.json")

	configuration, err := config.Load(path)

	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected os.ErrNotExist, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	var pathError *os.PathError

	if !errors.As(err, &pathError) {
		t.Fatalf("expected *os.PathError, got %T: %v", err, err)
	}

	if pathError.Path != path {
		t.Fatalf("expected path %q, got %q", path, pathError.Path)
	}
}

func TestLoadPreservesJSONSyntaxError(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main",
			}
		}
	}`

	path := writeConfigurationFile(t, input)

	configuration, err := config.Load(path)

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	var syntaxError *json.SyntaxError

	if !errors.As(err, &syntaxError) {
		t.Fatalf("expected *json.SyntaxError, got %T: %v", err, err)
	}
}

func TestLoadIncludesFilePathInDecodeError(t *testing.T) {
	t.Parallel()

	path := writeConfigurationFile(t, `{"packages":}`)

	configuration, err := config.Load(path)

	if err == nil {
		t.Fatal("expected configuration error")
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	if !strings.Contains(err.Error(), strconv.Quote(path)) {
		t.Fatalf("expected quoted file path in error, got %v", err)
	}

	var syntaxError *json.SyntaxError

	if !errors.As(err, &syntaxError) {
		t.Fatalf("expected *json.SyntaxError, got %T: %v", err, err)
	}
}

func TestLoadPreservesPackageValidationError(t *testing.T) {
	t.Parallel()

	const content = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": ""
			}
		}
	}`

	path := writeConfigurationFile(t, content)

	configuration, err := config.Load(path)

	if !errors.Is(err, distribution.ErrEmptyPackageBranch) {
		t.Fatalf("expected ErrEmptyPackageBranch, got %v", err)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	if !strings.Contains(err.Error(), strconv.Quote(path)) {
		t.Fatalf("expected quoted file path in error, got %v", err)
	}

	if !strings.Contains(err.Error(), `package "core"`) {
		t.Fatalf("expected package name in error, got %v", err)
	}
}

func writeConfigurationFile(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "nomadrelay-dist.json")

	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("unable to create configuration file: %v", err)
	}

	return path
}
