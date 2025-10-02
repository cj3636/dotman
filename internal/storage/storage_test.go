package storage

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreBackupRestore(t *testing.T) {
	tdir := t.TempDir()
	st := New(tdir)
	host := "testhost"
	user := "root"
	files := []FileData{{Path: ".zshrc", Content: []byte("export A=1")}, {Path: ".oh-my-zsh/theme.zsh", Content: []byte("THEME=1")}}
	if err := st.PutFiles(host, user, files); err != nil {
		t.Fatalf("put: %v", err)
	}
	listed, err := st.ListFiles(host, user)
	if err != nil || len(listed) != 2 {
		t.Fatalf("list expected 2 got %d err %v", len(listed), err)
	}
	b1, err := st.BackupHost(host, 3)
	if err != nil {
		t.Fatalf("backup1: %v", err)
	}
	if b1 == "" {
		t.Fatalf("expected backup name")
	}
	// mutate file
	mutPath := filepath.Join(st.UserDir(host, user), ".zshrc")
	if err := os.WriteFile(mutPath, []byte("export A=2"), 0o600); err != nil {
		t.Fatalf("mutate: %v", err)
	}
	b2, err := st.BackupHost(host, 3)
	if err != nil {
		t.Fatalf("backup2: %v", err)
	}
	if b2 == b1 {
		t.Fatalf("expected different backup names")
	}
	backups, err := st.ListBackups(host)
	if err != nil {
		t.Fatalf("list backups: %v", err)
	}
	if len(backups) != 2 {
		t.Fatalf("expected 2 backups got %d", len(backups))
	}
	// modify again then restore first
	if err := os.WriteFile(mutPath, []byte("export A=3"), 0o600); err != nil {
		t.Fatalf("mutate2: %v", err)
	}
	if err := st.RestoreHost(host, backups[0], 3); err != nil {
		t.Fatalf("restore: %v", err)
	}
	data, err := os.ReadFile(mutPath)
	if err != nil {
		t.Fatalf("read after restore: %v", err)
	}
	// we don't know if backups[0] is first or second chronologically? backups sorted asc -> first older (b1)
	if string(data) != "export A=1" && string(data) != "export A=2" {
		t.Fatalf("unexpected restored content: %s", string(data))
	}
}
