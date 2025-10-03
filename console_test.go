package console

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestPrintAndStatus(t *testing.T) {
	buf := &bytes.Buffer{}
	Print("hello %s", "world", WithWriter(buf))
	if !strings.Contains(buf.String(), "hello world") {
		t.Fatalf("missing print output")
	}
	buf.Reset()
	Status(Info, "listening on %s", ":1234")
	if !strings.Contains(buf.String(), "") { /* no-op just exercise */
	}
}

func TestStatusCtxAndMulti(t *testing.T) {
	ctx := WithRequestID(context.Background(), "abc123")
	ctx = WithUser(ctx, "alice")
	StatusCtx(ctx, Warn, "rate limit")
	StatusMulti([]Kind{Info, Warn}, "combined message")
	StatusMulti(nil, "plain")
}

func TestANSIHelpers(t *testing.T) {
	styled := "\x1b[31mRED\x1b[0m TEXT"
	if visibleLen(styled) != len("RED TEXT") {
		t.Fatalf("visibleLen mismatch")
	}
	trunc := truncateVisiblePreserveANSI(styled, 3)
	if !strings.Contains(trunc, "RED") {
		t.Fatalf("truncate lost text: %q", trunc)
	}
	r := runeAtVisiblePreserveANSI(styled, 1)
	if r != 'E' {
		t.Fatalf("expected E got %c", r)
	}
}
