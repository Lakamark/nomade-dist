package config_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Lakamark/nomad-relay-dist/internal/config"
)

func TestDecodeRejectsDuplicatePackageDestinations(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/distribution.git",
				"branch": "main"
			},
			"toolkit": {
				"prefix": "packages/toolkit",
				"remote": "https://example.com/distribution.git",
				"branch": "main"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, config.ErrDuplicatePackageDestination) {
		t.Fatalf(
			"expected ErrDuplicatePackageDestination, got %v",
			err,
		)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}
}

func TestDecodeAcceptsSameRemoteWithDifferentBranches(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/distribution.git",
				"branch": "core"
			},
			"toolkit": {
				"prefix": "packages/toolkit",
				"remote": "https://example.com/distribution.git",
				"branch": "toolkit"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	if configuration == nil {
		t.Fatal("expected a configuration")
	}

	for _, name := range []string{"core", "toolkit"} {
		pkg, err := configuration.Package(name)
		if err != nil {
			t.Fatalf("unable to retrieve package %q: %v", name, err)
		}

		if pkg.Branch() != name {
			t.Fatalf("expected branch %q, got %q", name, pkg.Branch())
		}
	}
}

func TestDecodeAcceptsDifferentRemotesWithSameBranch(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			},
			"toolkit": {
				"prefix": "packages/toolkit",
				"remote": "https://example.com/toolkit.git",
				"branch": "main"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	if configuration == nil {
		t.Fatal("expected a configuration")
	}

	for _, name := range []string{"core", "toolkit"} {
		pkg, err := configuration.Package(name)
		if err != nil {
			t.Fatalf("unable to retrieve package %q: %v", name, err)
		}

		expectedRemote := "https://example.com/" + name + ".git"

		if pkg.Remote() != expectedRemote {
			t.Fatalf("expected remote %q, got %q",
				expectedRemote, pkg.Remote())
		}

		if pkg.Branch() != "main" {
			t.Fatalf("expected main branch, got %q", pkg.Branch())
		}
	}
}

func TestDecodeAcceptsSamePrefixWithDifferentDestinations(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/core.git",
				"branch": "main"
			},
			"core-mirror": {
				"prefix": "packages/core",
				"remote": "https://example.com/core-mirror.git",
				"branch": "main"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))
	if err != nil {
		t.Fatalf("unexpected configuration error: %v", err)
	}

	if configuration == nil {
		t.Fatal("expected a configuration")
	}

	for _, name := range []string{"core", "core-mirror"} {
		pkg, err := configuration.Package(name)
		if err != nil {
			t.Fatalf("unable to retrieve package %q: %v", name, err)
		}

		if pkg.Prefix() != "packages/core" {
			t.Fatalf("unexpected package prefix: %q", pkg.Prefix())
		}

		expectedRemote := "https://example.com/" + name + ".git"

		if pkg.Remote() != expectedRemote {
			t.Fatalf("expected remote %q, got %q",
				expectedRemote, pkg.Remote())
		}
	}
}

func TestDecodeReportsDuplicateDestinationDeterministically(t *testing.T) {
	t.Parallel()

	const input = `{
		"packages": {
			"toolkit": {
				"prefix": "packages/toolkit",
				"remote": "https://example.com/distribution.git",
				"branch": "main"
			},
			"core": {
				"prefix": "packages/core",
				"remote": "https://example.com/distribution.git",
				"branch": "main"
			}
		}
	}`

	configuration, err := config.Decode(strings.NewReader(input))

	if !errors.Is(err, config.ErrDuplicatePackageDestination) {
		t.Fatalf(
			"expected ErrDuplicatePackageDestination, got %v",
			err,
		)
	}

	if configuration != nil {
		t.Fatal("expected a nil configuration")
	}

	const expected = `packages "core" and "toolkit"`

	if !strings.Contains(err.Error(), expected) {
		t.Fatalf("expected %q in error, got %v", expected, err)
	}

	if strings.Contains(err.Error(), "https://example.com/distribution.git") {
		t.Fatalf("unexpected remote URL in error: %v", err)
	}
}
