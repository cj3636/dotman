package main

import (
	"runtime"
	"testing"
)

// ensure resolveBaseToken uses defaults when no stored creds.
func TestResolveBaseTokenDefaults(t *testing.T) {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	b, tok := resolveBaseToken("", "")
	if b == "" || tok != "" { // base should default, token empty
		t.Fatalf("unexpected defaults: base=%s tok=%s", b, tok)
	}
}

// ensure stored creds are used when flags are empty.
func TestResolveBaseTokenStored(t *testing.T) {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	_ = saveAuth("http://x", "t1")
	b, tok := resolveBaseToken("", "")
	if b != "http://x" || tok != "t1" {
		t.Fatalf("unexpected resolve: base=%s tok=%s", b, tok)
	}
}

// ensure explicit flags override stored values.
func TestResolveBaseTokenFlagOverrides(t *testing.T) {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	_ = saveAuth("http://stored", "storedtok")
	b, tok := resolveBaseToken("http://flag", "flagtok")
	if b != "http://flag" || tok != "flagtok" {
		t.Fatalf("flags didn't override: base=%s tok=%s", b, tok)
	}
}
