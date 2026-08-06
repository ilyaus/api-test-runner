package auth

import (
	"encoding/json"
	"fmt"
	"os"
)

// Load parses a flat name→value JSON document (per
// contracts/auth-config.schema.json) into an AuthConfig.
func Load(data []byte) (AuthConfig, error) {
	values := map[string]string{}
	if err := json.Unmarshal(data, &values); err != nil {
		return AuthConfig{}, fmt.Errorf("auth config must be a JSON object of string values: %w", err)
	}
	if len(values) == 0 {
		return AuthConfig{}, fmt.Errorf("auth config must define at least one named value")
	}
	return AuthConfig{Values: values}, nil
}

// LoadFile reads and parses an auth config JSON file.
func LoadFile(path string) (AuthConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return AuthConfig{}, err
	}
	return Load(b)
}
