// Package config loads and validates package distribution configurations.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/Lakamark/nomad-relay-dist/internal/distribution"
)

// maxConfigurationSize limits configuration documents to 1 MiB.
const maxConfigurationSize = 1 << 20

// Config represents a package distribution configuration.
type Config struct {
	packages map[string]distribution.Package
}

// packageNamePattern matches lowercase package identifiers
// with optional digits and hyphen-separated segments.
var packageNamePattern = regexp.MustCompile(
	`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`,
)

// rawConfig represents the JSON configuration structure.
type rawConfig struct {
	Packages map[string]rawPackage `json:"packages"`
}

// packageDestination identifies a distribution destination
// by its remote and branch.
type packageDestination struct {
	remote string
	branch string
}

// rawPackage represents a package definition before validation.
type rawPackage struct {
	Prefix string `json:"prefix"`
	Remote string `json:"remote"`
	Branch string `json:"branch"`
}

// Decode reads a package distribution configuration from a reader.
func Decode(reader io.Reader) (*Config, error) {
	document, err := io.ReadAll(
		io.LimitReader(reader, maxConfigurationSize+1),
	)
	if err != nil {
		return nil, err
	}

	if len(document) > maxConfigurationSize {
		return nil, ErrConfigurationTooLarge
	}

	var raw *rawConfig

	decoder := json.NewDecoder(bytes.NewReader(document))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&raw); err != nil {
		if err == io.EOF {
			return nil, errors.Join(ErrEmptyConfiguration, err)
		}

		return nil, err
	}

	var trailing json.RawMessage

	if err := decoder.Decode(&trailing); err != io.EOF {
		if err != nil {
			return nil, err
		}

		return nil, ErrMultipleJSONValues
	}

	if raw == nil {
		return nil, ErrNullConfiguration
	}

	if err := validateJSONKeys(bytes.NewReader(document)); err != nil {
		return nil, err
	}

	if len(raw.Packages) == 0 {
		return nil, ErrNoPackages
	}

	packages := make(map[string]distribution.Package, len(raw.Packages))
	destinations := make(map[packageDestination]string, len(raw.Packages))

	for _, name := range slices.Sorted(maps.Keys(raw.Packages)) {
		if strings.TrimSpace(name) == "" {
			return nil, ErrEmptyPackageName
		}

		if !packageNamePattern.MatchString(name) {
			return nil, fmt.Errorf("%w: %q", ErrInvalidPackageName, name)
		}

		definition := raw.Packages[name]

		pkg, err := distribution.NewPackage(
			definition.Prefix,
			definition.Remote,
			definition.Branch,
		)
		if err != nil {
			return nil, fmt.Errorf("package %q: %w", name, err)
		}

		destination := packageDestination{
			remote: pkg.Remote(),
			branch: pkg.Branch(),
		}

		if existing, found := destinations[destination]; found {
			return nil, fmt.Errorf(
				"%w: packages %q and %q",
				ErrDuplicatePackageDestination,
				existing,
				name,
			)
		}

		destinations[destination] = name
		packages[name] = pkg
	}

	return &Config{
		packages: packages,
	}, nil
}

// Package returns the distribution package associated
// with the given identifier.
func (c *Config) Package(name string) (distribution.Package, error) {
	pkg, ok := c.packages[name]
	if !ok {
		return distribution.Package{}, ErrPackageNotFound
	}

	return pkg, nil
}
