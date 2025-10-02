package storage

import "testing"

func TestNormalizeNewlines(t *testing.T) {
	cases := []struct{ in, want string }{
		{"line1\r\nline2\r\n", "line1\nline2\n"},
		{"line1\rline2\r", "line1\nline2\n"},
		{"nochange\n", "nochange\n"},
	}
	for i, c := range cases {
		got := string(NormalizeNewlines([]byte(c.in)))
		if got != c.want {
			t.Fatalf("case %d want %q got %q", i, c.want, got)
		}
	}
	// Binary (contains NUL) should not change CRLF
	bin := []byte{'A', '\r', '\n', 0x00, 'B', '\r', '\n'}
	res := NormalizeNewlines(bin)
	if string(res) != string(bin) {
		t.Fatalf("binary unexpectedly modified")
	}
}
