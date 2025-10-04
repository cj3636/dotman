package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

type clientAuth struct {
	BaseURL string    `json:"base_url"`
	Token   string    `json:"token"`
	SavedAt time.Time `json:"saved_at"`
}

func authPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "dotman")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "auth.json"), nil
}

func saveAuth(a clientAuth) error {
	p, err := authPath()
	if err != nil {
		return err
	}
	b, err := json.MarshalIndent(a, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, b, 0o600)
}

func loadAuth() (clientAuth, error) {
	p, err := authPath()
	if err != nil {
		return clientAuth{}, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return clientAuth{}, err
	}
	var a clientAuth
	if err := json.Unmarshal(b, &a); err != nil {
		return clientAuth{}, err
	}
	return a, nil
}

func deleteAuth() error {
	p, err := authPath()
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return nil
}
