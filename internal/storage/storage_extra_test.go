package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPutFilesPathTraversal(t *testing.T) {
	st := New(t.TempDir())
	err := st.PutFiles("h", "root", []FileData{{Path: "../evil", Content: []byte("x")}})
	if err == nil {
		t.Fatalf("expected traversal error")
	}
}

func TestDeleteAndPurgeHost(t *testing.T) {
	st := New(t.TempDir())
	if err := st.PutFiles("h", "root", []FileData{{Path: "a.txt", Content: []byte("x")}}); err != nil {
		t.Fatal(err)
	}
	if err := st.DeletePath("h", filepath.Join(UserBaseRelative("root"), "a.txt")); err != nil {
		t.Fatalf("delete: %v", err)
	}
	files, err := st.ListFiles("h", "root")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 0 {
		t.Fatalf("expected 0 files after delete")
	}
	if err := st.PurgeHost("h"); err != nil {
		t.Fatalf("purge: %v", err)
	}
	hostDir := st.HostDir("h")
	if _, err := os.Stat(hostDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected host dir gone")
	}
}

func TestListUsers(t *testing.T) {
	st := New(t.TempDir())
	// create root + two users
	if err := st.PutFiles("h", "root", []FileData{{Path: ".z", Content: []byte("x")}}); err != nil {
		t.Fatal(err)
	}
	if err := st.PutFiles("h", "alice", []FileData{{Path: ".a", Content: []byte("y")}}); err != nil {
		t.Fatal(err)
	}
	if err := st.PutFiles("h", "bob", []FileData{{Path: ".b", Content: []byte("z")}}); err != nil {
		t.Fatal(err)
	}
	users, err := st.ListUsers("h")
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 3 {
		t.Fatalf("expected 3 users got %d: %v", len(users), users)
	}
}

func TestBackupHostMissing(t *testing.T) {
	st := New(t.TempDir())
	if _, err := st.BackupHost("nope", 1); err == nil {
		t.Fatalf("expected error backing up missing host")
	}
}
