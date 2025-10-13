package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Test WriteEncryptedYAML and ReadEncryptedYAML round-trip for ClientConfig
func TestEncryptedYAMLClientRoundTrip(t *testing.T) {
	dir := t.TempDir()
	// Override home env so ClientConfigPath points into temp
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	cp, err := ClientConfigPath()
	if err != nil {
		t.Fatalf("ClientConfigPath: %v", err)
	}
	in := DefaultClient()
	in.ServerHost = "http://127.0.0.1:9000"
	in.Token = "unit-token"
	if err := WriteEncryptedYAML(cp, in); err != nil {
		t.Fatalf("WriteEncryptedYAML: %v", err)
	}
	var out ClientConfig
	if err := ReadEncryptedYAML(cp, &out); err != nil {
		t.Fatalf("ReadEncryptedYAML: %v", err)
	}
	if out.ServerHost != in.ServerHost || out.Token != in.Token {
		t.Fatalf("mismatch after round-trip: got host=%s token=%s", out.ServerHost, out.Token)
	}
}

// Ensure plaintext fallback works when file contains YAML without encryption.
func TestPlaintextYAMLFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "plain.yaml")
	// Minimal ClientConfig YAML
	data := []byte("server_host: \"http://localhost:8787\"\ntoken: \"abc123\"\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write plain: %v", err)
	}
	var cfg ClientConfig
	if err := ReadEncryptedYAML(path, &cfg); err != nil {
		t.Fatalf("ReadEncryptedYAML (plain): %v", err)
	}
	if cfg.ServerHost == "" || cfg.Token == "" {
		t.Fatalf("fallback failed: got host=%q token=%q", cfg.ServerHost, cfg.Token)
	}
}
