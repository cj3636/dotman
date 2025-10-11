//go:build windows || linux
// +build windows linux

package config

import (
	"bytes"
	"testing"
)

func TestEncryptDecryptRoundTrip(t *testing.T) {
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
