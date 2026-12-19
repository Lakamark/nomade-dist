package config

import (
	"fmt"
	"os"
)

// Load reads and validates a configuration file.
func Load(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	configuration, err := Decode(file)
	if err != nil {
		return nil, fmt.Errorf("load configuration %q: %w", path, err)
	}

	return configuration, nil
}
