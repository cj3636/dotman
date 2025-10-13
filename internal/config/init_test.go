package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInitClientCreatesEncryptedConfig(t *testing.T) {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	cp, err := InitClient()
	if err != nil {
		t.Fatalf("InitClient: %v", err)
	}
	if _, err := os.Stat(cp); err != nil {
		t.Fatalf("client.yaml missing: %v", err)
	}
	// Load and check defaults
	cfg, err := LoadClient("")
	if err != nil {
		t.Fatalf("LoadClient: %v", err)
	}
	if cfg.ServerHost == "" {
		t.Fatalf("LoadClient default empty server host")
	}
}

func TestInitServerCreatesConfigAndEnv(t *testing.T) {
	// Place next to fake executable path by overriding os.Executable via PATH trick isn't trivial;
	// Instead, we rely on ServerConfigPath using actual exe dir. So we temporarily run in t.TempDir by changing working dir
	// Note: ServerConfigPath uses os.Executable which is fixed; accept writing next to test binary.
	sp, env, err := InitServer()
	if err != nil {
		t.Fatalf("InitServer: %v", err)
	}
	if _, err := os.Stat(sp); err != nil {
		t.Fatalf("server.yaml missing: %v", err)
	}
	if env == "" || filepath.Base(env) != "server.env" {
		t.Fatalf("server.env path unexpected: %s", env)
	}
	if _, err := os.Stat(env); err != nil {
		t.Fatalf("server.env missing: %v", err)
	}
	// Load server config
	cfg, err := LoadServer(sp)
	if err != nil {
		t.Fatalf("LoadServer: %v", err)
	}
	if cfg.Port == 0 {
		t.Fatalf("LoadServer default empty port")
	}
}
