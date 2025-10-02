package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Config holds server + client shared configuration.
type Config struct {
	DataDir             string        `json:"data_dir"`
	Port                int           `json:"port"`
	HostUsers           []string      `json:"host_users"`
	IncludePatterns     []string      `json:"include_patterns"`
	Token               string        `json:"token"`
	BackupInterval      time.Duration `json:"backup_interval"`
	MaxBackups          int           `json:"max_backups"`
	MaxFileSizeBytes    int64         `json:"max_file_size_bytes"`
	MaxRequestSizeBytes int64         `json:"max_request_size_bytes"`
	DisableNewlineNorm  bool          `json:"disable_newline_normalize"`
}

func Default() Config {
	return Config{
		DataDir:             "data",
		Port:                8787,
		HostUsers:           []string{"root", "cjserver"},
		IncludePatterns:     []string{".zshrc", ".nanorc", ".zprofile", ".zlogin", ".zlogout", ".oh-my-zsh"},
		Token:               os.Getenv("DOTMAN_TOKEN"),
		BackupInterval:      6 * time.Hour,
		MaxBackups:          5,
		MaxFileSizeBytes:    2 * 1024 * 1024,  // 2MB default per file
		MaxRequestSizeBytes: 10 * 1024 * 1024, // 10MB per upload batch
		DisableNewlineNorm:  false,
	}
}

// Load will read config file if present; if not returns defaults (no error).
func Load(path string) (Config, error) {
	cfg := Default()
	if path != "" {
		b, err := os.ReadFile(path)
		if err == nil {
			_ = json.Unmarshal(b, &cfg) // ignore parse error fallback earlier defaults
		}
	}
	ApplyEnv(&cfg)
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

// ApplyEnv overrides config via environment variables.
func ApplyEnv(c *Config) {
	if v := os.Getenv("DOTMAN_PORT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.Port = n
		}
	}
	if v := os.Getenv("DOTMAN_DATA_DIR"); v != "" {
		c.DataDir = v
	}
	if v := os.Getenv("DOTMAN_USERS"); v != "" {
		c.HostUsers = filteredSplit(v)
	}
	if v := os.Getenv("DOTMAN_INCLUDE"); v != "" {
		c.IncludePatterns = filteredSplit(v)
	}
	if v := os.Getenv("DOTMAN_TOKEN"); v != "" {
		c.Token = v
	}
	if v := os.Getenv("DOTMAN_BACKUP_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			c.BackupInterval = d
		}
	}
	if v := os.Getenv("DOTMAN_MAX_BACKUPS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			c.MaxBackups = n
		}
	}
	if v := os.Getenv("DOTMAN_MAX_FILE_MB"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			c.MaxFileSizeBytes = int64(f * 1024 * 1024)
		}
	}
	if v := os.Getenv("DOTMAN_MAX_REQUEST_MB"); v != "" {
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			c.MaxRequestSizeBytes = int64(f * 1024 * 1024)
		}
	}
	if v := os.Getenv("DOTMAN_DISABLE_NEWLINE_NORMALIZE"); v == "1" || strings.ToLower(v) == "true" {
		c.DisableNewlineNorm = true
	}
}

func filteredSplit(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
