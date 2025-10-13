package main

import (
	"runtime"
	"testing"
)

// Test saveAuth/loadAuth/deleteAuth sequence using temp home dir
func TestAuthHelpersRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	base := "http://127.0.0.1:9999"
	tok := "tok-xyz"
	if err := saveAuth(base, tok); err != nil {
		t.Fatalf("saveAuth: %v", err)
	}
	b, tkn, err := loadAuth()
	if err != nil {
		t.Fatalf("loadAuth: %v", err)
	}
	if b != base || tkn != tok {
		t.Fatalf("auth mismatch: got base=%s token=%s", b, tkn)
	}
	if err := deleteAuth(); err != nil {
		t.Fatalf("deleteAuth: %v", err)
	}
	if _, _, err := loadAuth(); err == nil {
		t.Fatalf("expected error after deleteAuth")
	}
}
