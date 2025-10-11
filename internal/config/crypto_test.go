//go:build windows || linux
// +build windows linux

package config

import (
	"bytes"
	"os/exec"
	"runtime"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
	// On Linux, require a GPG secret key. If missing, skip to avoid CI dependency on GPG keyring.
	if runtime.GOOS == "linux" {
		cmd := exec.Command("gpg", "--batch", "--with-colons", "--list-secret-keys")
		out, err := cmd.Output()
		if err != nil || len(out) == 0 {
			t.Skip("skipping: no GPG secret keys available in CI")
		}
	}
	secret := []byte("dotman-test-secret")
	enc, err := EncryptBytes(secret)
	if err != nil {
		t.Fatalf("EncryptBytes failed: %v", err)
	}
	dec, err := DecryptBytes(enc)
	if err != nil {
		t.Fatalf("DecryptBytes failed: %v", err)
	}
	if !bytes.Equal(secret, dec) {
		t.Errorf("Round-trip failed: got %q, want %q", dec, secret)
	}
}
