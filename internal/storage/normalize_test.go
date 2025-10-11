package storage

import "testing"

func TestNormalizeNewlinesCRLF(t *testing.T) {
	in := []byte("LINE1\r\nLINE2\r\n")
	out := NormalizeNewlines(in)
	if string(out) != "LINE1\nLINE2\n" {
		t.Fatalf("expected LF-only, got %q", string(out))
	}
}

func TestNormalizeNewlinesCROnly(t *testing.T) {
	in := []byte("A\rB\r")
	out := NormalizeNewlines(in)
	if string(out) != "A\nB\n" {
		t.Fatalf("expected LF-only, got %q", string(out))
	}
}

func TestNormalizeNewlinesBinarySkip(t *testing.T) {
	// includes NUL byte -> should skip normalization
	in := []byte{'A', 0, '\r', 'B', '\n'}
	out := NormalizeNewlines(in)
	if string(out) != string(in) {
		t.Fatalf("binary content should not be normalized")
	}
}
