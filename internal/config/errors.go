package config

import "errors"

// ErrPackageNotFound indicates that the requested package
// is not defined in the configuration.
var ErrPackageNotFound = errors.New("package not found")

// ErrMultipleJSONValues indicates that the configuration
// contains more than one JSON value.
var ErrMultipleJSONValues = errors.New("configuration must contain a single JSON value")

// ErrEmptyConfiguration indicates that the configuration
// contains no JSON document.
var ErrEmptyConfiguration = errors.New("configuration is empty")

// ErrNoPackages indicates that the configuration does not
// define any distribution packages.
var ErrNoPackages = errors.New("configuration must define at least one package")

// ErrNullConfiguration indicates that the configuration
// document contains a JSON null value.
var ErrNullConfiguration = errors.New("configuration must not be null")

// ErrEmptyPackageName indicates that a package identifier
// is empty or contains only whitespace.
var ErrEmptyPackageName = errors.New("package name must not be empty")

// ErrInvalidPackageName indicates that a package identifier
// does not follow the supported naming convention.
var ErrInvalidPackageName = errors.New("invalid package name")

// ErrDuplicateJSONKey indicates that a JSON object contains
// multiple properties with the same key.
var ErrDuplicateJSONKey = errors.New("duplicate JSON key")

// ErrInvalidPropertyCase indicates that a JSON property
// does not match its required casing.
var ErrInvalidPropertyCase = errors.New("invalid JSON property casing")

// ErrConfigurationTooLarge indicates that the configuration
// exceeds the supported document size.
var ErrConfigurationTooLarge = errors.New(
	"configuration exceeds the maximum allowed size",
)

// ErrDuplicatePackageDestination indicates that multiple packages
// target the same remote and branch.
var ErrDuplicatePackageDestination = errors.New(
	"duplicate package destination",
)
