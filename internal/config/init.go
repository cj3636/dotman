package config

import (
	"bytes"
	"os"
	"path/filepath"
)

// InitServer writes default server.yaml (encrypted) and a server.env with docs comments next to the binary.
func InitServer() (string, string, error) {
	sp, err := ServerConfigPath()
	if err != nil {
		return "", "", err
	}
	if err := WriteEncryptedYAML(sp, DefaultServer()); err != nil {
		return "", "", err
	}
	envPath := filepath.Join(filepath.Dir(sp), "server.env")
	var buf bytes.Buffer
	buf.WriteString("# DotMan Server Environment (generated)\n")
	buf.WriteString("# Hostname for data layout segregation\nDOTMAN_HOSTNAME=\n")
	buf.WriteString("# Port to listen on\nDOTMAN_PORT=8787\n")
	buf.WriteString("# Shared auth token\nDOTMAN_TOKEN=\n")
	buf.WriteString("# Backup interval (e.g. 6h, 24h)\nDOTMAN_BACKUP_INTERVAL=6h\n")
	buf.WriteString("# Max backups to keep (min 1)\nDOTMAN_MAX_BACKUPS=5\n")
	buf.WriteString("# Max file size (bytes)\nDOTMAN_MAX_FILE_SIZE=2097152\n")
	buf.WriteString("# Max request size (bytes)\nDOTMAN_MAX_REQUEST_SIZE=10485760\n")
	if err := os.WriteFile(envPath, buf.Bytes(), 0o644); err != nil {
		return sp, "", err
	}
	return sp, envPath, nil
}

// InitClient writes default client.yaml (encrypted) in user home.
func InitClient() (string, error) {
	cp, err := ClientConfigPath()
	if err != nil {
		return "", err
	}
	if err := WriteEncryptedYAML(cp, DefaultClient()); err != nil {
		return "", err
	}
	return cp, nil
}

// Loaders
func LoadServer(path string) (ServerConfig, error) {
	if path == "" {
		p, err := ServerConfigPath()
		if err != nil {
			return ServerConfig{}, err
		}
		path = p
	}
	var cfg ServerConfig
	if err := ReadEncryptedYAML(path, &cfg); err != nil {
		return ServerConfig{}, err
	}
	return cfg, nil
}

func LoadClient(path string) (ClientConfig, error) {
	if path == "" {
		p, err := ClientConfigPath()
		if err != nil {
			return ClientConfig{}, err
		}
		path = p
	}
	var cfg ClientConfig
	if err := ReadEncryptedYAML(path, &cfg); err != nil {
		return ClientConfig{}, err
	}
	return cfg, nil
}
