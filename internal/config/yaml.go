package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// WriteEncryptedYAML marshals v to YAML and writes encrypted content to path.
func WriteEncryptedYAML(path string, v any) error {
	y, err := yaml.Marshal(v)
	if err != nil {
		return err
	}
	enc, err := EncryptBytes(y)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// Store encrypted data at requested path (binary content with .yaml name).
	return os.WriteFile(path, enc, 0o600)
}

// ReadEncryptedYAML reads encrypted YAML from path and unmarshals into v.
func ReadEncryptedYAML(path string, v any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// Try decrypt first
	if dec, derr := DecryptBytes(b); derr == nil {
		if err := yaml.Unmarshal(dec, v); err != nil {
			return err
		}
		return nil
	}
	// Fallback: plaintext YAML (useful on Windows dev where encryption may be unavailable)
	if err := yaml.Unmarshal(b, v); err != nil {
		return err
	}
	return nil
}
