package config

// Legacy config removed. See types.go, yaml.go, crypto.go, init.go for new config system.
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
