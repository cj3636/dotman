package config

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// ServerConfig represents server.yaml (encrypted at rest).
type ServerConfig struct {
	Hostname       string `yaml:"hostname"`
	Port           int    `yaml:"port"`
	Token          string `yaml:"token"`           // stored only in encrypted file
	BackupInterval string `yaml:"backup_interval"` // e.g. "6h"
	MaxBackups     int    `yaml:"max_backups"`
	MaxFileSize    int64  `yaml:"max_file_size"`    // bytes
	MaxRequestSize int64  `yaml:"max_request_size"` // bytes
}

// ClientConfig represents client.yaml (encrypted at rest).
type ClientConfig struct {
	ServerHost     string `yaml:"server_host"`
	Token          string `yaml:"token"` // stored only in encrypted file
	BackupDir      string `yaml:"backup_dir"`
	MaxFileSize    int64  `yaml:"max_file_size"`
	MaxRequestSize int64  `yaml:"max_request_size"`
}

// Defaults
func DefaultServer() ServerConfig {
	return ServerConfig{
		Hostname:       "localhost",
		Port:           8787,
		Token:          "CHANGE_ME_TOKEN",
		BackupInterval: "6h",
		MaxBackups:     5,
		MaxFileSize:    2 * 1024 * 1024,
		MaxRequestSize: 10 * 1024 * 1024,
	}
}

func DefaultClient() ClientConfig {
	return ClientConfig{
		ServerHost:     "http://localhost:8787",
		Token:          "CHANGE_ME_TOKEN",
		BackupDir:      "./backups",
		MaxFileSize:    2 * 1024 * 1024,
		MaxRequestSize: 10 * 1024 * 1024,
	}
}

// Resolve paths
func ServerConfigPath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	return filepath.Join(dir, "server.yaml"), nil
}

func ClientConfigPath() (string, error) {
	if runtime.GOOS == "windows" {
		home := os.Getenv("USERPROFILE")
		if home == "" {
			return "", errors.New("USERPROFILE not set")
		}
		return filepath.Join(home, "client.yaml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "client.yaml"), nil
}

// Parse helper
func (s ServerConfig) BackupIntervalDuration() (time.Duration, error) {
	return time.ParseDuration(s.BackupInterval)
}
