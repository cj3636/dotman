package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	c := Default()
	if c.Port == 0 || c.DataDir == "" || len(c.HostUsers) == 0 {
		t.Fatalf("unexpected defaults: %+v", c)
	}
	if c.BackupInterval <= 0 {
		t.Fatalf("expected positive backup interval")
	}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nope.json"))
	if err != nil {
		t.Fatalf("load error: %v", err)
	}
	if c.DataDir != Default().DataDir {
		t.Fatalf("expected defaults when file missing")
	}
}

func TestSaveAndLoad(t *testing.T) {
	td := t.TempDir()
	cfg := Default()
	cfg.Port = 9999
	p := filepath.Join(td, "cfg.json")
	if err := cfg.Save(p); err != nil {
		t.Fatalf("save: %v", err)
	}
	loaded, err := Load(p)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Port != 9999 {
		t.Fatalf("expected overridden port, got %d", loaded.Port)
	}
}

func TestApplyEnv(t *testing.T) {
	// clear relevant vars
	keys := []string{"DOTMAN_PORT", "DOTMAN_DATA_DIR", "DOTMAN_USERS", "DOTMAN_INCLUDE", "DOTMAN_TOKEN", "DOTMAN_BACKUP_INTERVAL", "DOTMAN_MAX_BACKUPS", "DOTMAN_MAX_FILE_MB", "DOTMAN_MAX_REQUEST_MB", "DOTMAN_DISABLE_NEWLINE_NORMALIZE"}
	for _, k := range keys {
		os.Unsetenv(k)
	}
	c := Default()
	os.Setenv("DOTMAN_PORT", "1234")
	os.Setenv("DOTMAN_DATA_DIR", "/tmp/data")
	os.Setenv("DOTMAN_USERS", "root,alice,, ,bob")
	os.Setenv("DOTMAN_INCLUDE", ".zshrc,.nanorc")
	os.Setenv("DOTMAN_TOKEN", "tok123")
	os.Setenv("DOTMAN_BACKUP_INTERVAL", "30m")
	os.Setenv("DOTMAN_MAX_BACKUPS", "7")
	os.Setenv("DOTMAN_MAX_FILE_MB", "3.5")
	os.Setenv("DOTMAN_MAX_REQUEST_MB", "12")
	os.Setenv("DOTMAN_DISABLE_NEWLINE_NORMALIZE", "true")
	ApplyEnv(&c)
	if c.Port != 1234 || c.DataDir != "/tmp/data" || c.Token != "tok123" || !c.DisableNewlineNorm {
		t.Fatalf("env not applied: %+v", c)
	}
	if len(c.HostUsers) != 3 || c.HostUsers[1] != "alice" || c.HostUsers[2] != "bob" {
		t.Fatalf("unexpected users slice: %#v", c.HostUsers)
	}
	if len(c.IncludePatterns) != 2 {
		t.Fatalf("include patterns not set: %#v", c.IncludePatterns)
	}
	if d := c.BackupInterval; d != 30*time.Minute {
		t.Fatalf("backup interval wrong: %v", d)
	}
	if c.MaxBackups != 7 {
		t.Fatalf("max backups wrong")
	}
	if c.MaxFileSizeBytes != int64(3.5*1024*1024) {
		t.Fatalf("max file size bytes wrong: %d", c.MaxFileSizeBytes)
	}
	if c.MaxRequestSizeBytes != int64(12*1024*1024) {
		t.Fatalf("max req size wrong")
	}
}

func TestFilteredSplit(t *testing.T) {
	got := filteredSplit("a, b,, ,c ")
	want := []string{"a", "b", "c"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("want %v got %v", want, got)
	}
}
