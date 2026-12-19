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
