package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

// Config holds server + client shared configuration.
type Config struct {
	DataDir         string        `json:"data_dir"`
	Port            int           `json:"port"`
	HostUsers       []string      `json:"host_users"`
	IncludePatterns []string      `json:"include_patterns"`
	Token           string        `json:"token"`
	BackupInterval  time.Duration `json:"backup_interval"`
	MaxBackups      int           `json:"max_backups"`
}

func Default() Config {
	return Config{
		DataDir:         "data",
		Port:            8787,
		HostUsers:       []string{"root", "cjserver"},
		IncludePatterns: []string{".zshrc", ".nanorc", ".zprofile", ".zlogin", ".zlogout", ".oh-my-zsh"},
		Token:           os.Getenv("DOTMAN_TOKEN"),
		BackupInterval:  6 * time.Hour,
		MaxBackups:      5,
	}
}

// Load will read config file if present; if not returns defaults (no error).
func Load(path string) (Config, error) {
	if path == "" {
		return Default(), nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, err
	}
	cfg := Default()
	if err := json.Unmarshal(b, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Save writes config to disk (creates directories).
func (c Config) Save(path string) error {
	if path == "" {
		return errors.New("empty config path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}
