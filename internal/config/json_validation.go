package config

import (
	"encoding/json"
	"fmt"
	"io"
)

// jsonScope identifies the current configuration object.
type jsonScope uint8

const (
	rootScope jsonScope = iota
	packagesScope
	packageScope
)

// validateJSONKeys checks for duplicate keys and enforces
// exact property names after the initial schema decoding.
func validateJSONKeys(reader io.Reader) error {
	decoder := json.NewDecoder(reader)

	return checkJSONValue(decoder, rootScope)
}

// checkJSONValue validates object keys within a configuration
// document that has already passed schema decoding.
func checkJSONValue(decoder *json.Decoder, scope jsonScope) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	if token != json.Delim('{') {
		return nil
	}

	seen := make(map[string]struct{})

	for decoder.More() {
		token, err := decoder.Token()
		if err != nil {
			return err
		}

		key, ok := token.(string)
		if !ok {
			return fmt.Errorf("expected JSON object key, got %T", token)
		}

		if _, exists := seen[key]; exists {
			return fmt.Errorf("%w: %q", ErrDuplicateJSONKey, key)
		}

		seen[key] = struct{}{}

		if err := validatePropertyCase(scope, key); err != nil {
			return err
		}

		childScope := packageScope
		if scope == rootScope {
			childScope = packagesScope
		}

		if err := checkJSONValue(decoder, childScope); err != nil {
			return err
		}
	}

	_, err = decoder.Token()

	return err
}

// validatePropertyCase enforces exact JSON property names
// while leaving package identifiers to domain validation.
func validatePropertyCase(scope jsonScope, key string) error {
	switch scope {
	case rootScope:
		if key != "packages" {
			return fmt.Errorf("%w: %q", ErrInvalidPropertyCase, key)
		}

	case packageScope:
		switch key {
		case "prefix", "remote", "branch":
			return nil
		default:
			return fmt.Errorf("%w: %q", ErrInvalidPropertyCase, key)
		}
	}

	return nil
}
