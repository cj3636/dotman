package main

import (
	"errors"
	"os"
	"time"

	"DotMan/internal/config"
)

// saveAuth writes to encrypted client.yaml (server_host, token)
func saveAuth(base, token string) error {
	cp, err := config.ClientConfigPath()
	if err != nil {
		return err
	}
	// load existing (plaintext fallback supported)
	cfg := config.DefaultClient()
	_ = config.ReadEncryptedYAML(cp, &cfg)
	if base != "" {
		cfg.ServerHost = base
	}
	if token != "" {
		cfg.Token = token
	}
	if err := config.WriteEncryptedYAML(cp, cfg); err != nil {
		return err
	}
	_ = time.Now() // reserved for future SavedAt in config if desired
	return nil
}

// loadAuth reads client.yaml (encrypted at rest)
func loadAuth() (string, string, error) {
	cp, err := config.ClientConfigPath()
	if err != nil {
		return "", "", err
	}
	var cfg config.ClientConfig
	if err := config.ReadEncryptedYAML(cp, &cfg); err != nil {
		return "", "", err
	}
	if cfg.ServerHost == "" || cfg.Token == "" {
		return "", "", errors.New("invalid client.yaml (missing server_host or token)")
	}
	return cfg.ServerHost, cfg.Token, nil
}

// deleteAuth removes client.yaml to clear stored credentials
func deleteAuth() error {
	cp, err := config.ClientConfigPath()
	if err != nil {
		return err
	}
	if err := os.Remove(cp); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return nil
}
