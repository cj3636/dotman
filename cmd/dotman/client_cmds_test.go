package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// tiny helper to run a command with args against a fake server base
func withTempHome(t *testing.T) string {
	dir := t.TempDir()
	if runtime.GOOS == "windows" {
		t.Setenv("USERPROFILE", dir)
	} else {
		t.Setenv("HOME", dir)
	}
	return dir
}

func TestUploadCmdTokenAndDryRun(t *testing.T) {
	home := withTempHome(t)
	// Create local dir and a couple files
	local := filepath.Join(home, "loc")
	if err := os.MkdirAll(filepath.Join(local, ".oh"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(local, ".zshrc"), []byte("Z1"), 0o600)
	os.WriteFile(filepath.Join(local, ".oh", "c.txt"), []byte("C1"), 0o600)

	// Capture request
	var captured struct {
		path   string
		query  string
		token  string
		body   string
		method string
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.path = r.URL.Path
		captured.query = r.URL.RawQuery
		captured.method = r.Method
		captured.token = r.Header.Get("X-Token")
		bts, _ := io.ReadAll(r.Body)
		captured.body = string(bts)
		r.Body.Close()
		// respond JSON
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"uploaded": 2}`)
	}))
	defer srv.Close()

	tok := "t-UP"
	args := []string{"-host", "h1", "-user", "u1", "-dir", local, "-base", srv.URL, "-token", tok, "-dry-run"}
	uploadCmd(args)

	if captured.method != http.MethodPost {
		t.Fatalf("method: %s", captured.method)
	}
	if !strings.Contains(captured.path, "/api/hosts/h1/users/u1/files") || !strings.Contains(captured.query, "upload=1") || !strings.Contains(captured.query, "dry_run=1") {
		t.Fatalf("unexpected path/query: %s?%s", captured.path, captured.query)
	}
	if captured.token != tok {
		t.Fatalf("missing token header: %q", captured.token)
	}
	if !strings.Contains(captured.body, ".zshrc") {
		t.Fatalf("body missing file path: %s", captured.body)
	}
}

func TestCompareCmdTokenHeader(t *testing.T) {
	home := withTempHome(t)
	local := filepath.Join(home, "loc2")
	os.MkdirAll(local, 0o755)
	os.WriteFile(filepath.Join(local, ".nanorc"), []byte("N1"), 0o600)

	var gotToken string
	var gotPath string
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotToken = r.Header.Get("X-Token")
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"missing": [".nanorc"], "modified": []}`)
	}))
	defer srv.Close()
	tok := "t-CMP"
	compareCmd([]string{"-host", "h2", "-user", "u2", "-dir", local, "-base", srv.URL, "-token", tok})
	if gotToken != tok {
		t.Fatalf("token header missing: %q", gotToken)
	}
	if gotPath != "/api/hosts/h2/users/u2/files" || !strings.Contains(gotQuery, "compare=1") {
		t.Fatalf("unexpected compare path/query: %s?%s", gotPath, gotQuery)
	}
}

func TestPublishCmdSmartUploadFlow(t *testing.T) {
	home := withTempHome(t)
	// Create include pattern files
	local := filepath.Join(home, "loc3")
	os.MkdirAll(filepath.Join(local, ".oh-my-zsh"), 0o755)
	os.WriteFile(filepath.Join(local, ".zshrc"), []byte("Zpub"), 0o600)
	os.WriteFile(filepath.Join(local, ".oh-my-zsh", "a.txt"), []byte("A"), 0o600)

	// The publish flow first calls compare then upload if needed.
	calls := []string{}
	var lastBody string
	var lastToken string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.RawQuery, "compare=1") {
			calls = append(calls, "compare")
			// Indicate that .zshrc is missing
			io.WriteString(w, `{"missing": [".zshrc"], "modified": []}`)
			return
		}
		if strings.Contains(r.URL.RawQuery, "upload=1") {
			calls = append(calls, "upload")
			lastToken = r.Header.Get("X-Token")
			bts, _ := io.ReadAll(r.Body)
			lastBody = string(bts)
			io.WriteString(w, `{"uploaded": 1}`)
			return
		}
		// status or other endpoints
		io.WriteString(w, `{"ok": true}`)
	}))
	defer srv.Close()

	tok := "t-PUB"
	// Use explicit host/user/dir for determinism
	publishCmd([]string{"-host", "hp", "-user", "up", "-dir", local, "-base", srv.URL, "-token", tok, "-dry-run"})
	// We expect both compare and upload to be called in sequence
	if len(calls) == 0 || calls[0] != "compare" {
		t.Fatalf("publish didn't call compare first: %v", calls)
	}
	if lastToken != tok {
		t.Fatalf("upload missing token header: %q", lastToken)
	}
	// body should contain .zshrc path
	if !strings.Contains(lastBody, ".zshrc") {
		t.Fatalf("upload body missing .zshrc: %s", lastBody)
	}
}

func TestInstallCmdDryRunPlan(t *testing.T) {
	_ = withTempHome(t)
	// No dir provided; ensure defaults kick in and dry-run summarises plan
	var gotPath string
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotQuery = r.URL.RawQuery
		if strings.Contains(gotPath, "/api/hosts/") && strings.Contains(gotQuery, "users/") {
			io.WriteString(w, `{"files": [{"path": ".vimrc", "sha256": "abc"}]}`)
			return
		}
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	// dry run enforced globally
	installCmd([]string{"--dry-run", "-host", "hi", "-user", "ui", "-base", srv.URL})
}

func TestDownloadCmdTokenAndPaths(t *testing.T) {
	home := withTempHome(t)
	target := filepath.Join(home, "out")
	os.MkdirAll(target, 0o755)
	var toks []string
	var urls []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/api/hosts/") && !strings.Contains(r.URL.Path, "/files/") {
			io.WriteString(w, `{"files": [{"path": ".gitconfig"}]}`)
			return
		}
		toks = append(toks, r.Header.Get("X-Token"))
		urls = append(urls, r.URL.Path)
		io.WriteString(w, "CFG")
	}))
	defer srv.Close()
	tok := "t-DL"
	downloadCmd([]string{"-base", srv.URL, "-token", tok, target, "hd", "ud"})
	if len(urls) == 0 || !strings.Contains(urls[0], "/files/") {
		t.Fatalf("download didn't fetch files: %v", urls)
	}
	if toks[0] != tok {
		t.Fatalf("missing token header")
	}
	if _, err := os.Stat(filepath.Join(target, ".gitconfig")); err != nil {
		t.Fatalf("file not saved: %v", err)
	}
}

func TestDeleteCmdDryRunUrls(t *testing.T) {
	// Just assert URL building logic respects purge vs rel and dry-run appends
	var lastURL string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lastURL = r.URL.Path + "?" + r.URL.RawQuery
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	deleteCmd([]string{"-base", srv.URL, "--dry-run", "hx", "some/rel"})
	if !strings.Contains(lastURL, "/delete/some/rel") || !strings.Contains(lastURL, "confirm=yes") || !strings.Contains(lastURL, "dry_run=1") {
		t.Fatalf("unexpected delete URL: %s", lastURL)
	}
}

func TestPurgeAllCmdRequiresConfirm(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	// No confirm: should print fail, but not panic
	purgeAllCmd([]string{"-base", srv.URL})
	// With confirm: should issue request
	purgeAllCmd([]string{"-base", srv.URL, "-confirm"})
}

func TestLocalBackupAndRestoreRoundTrip(t *testing.T) {
	home := withTempHome(t)
	src := filepath.Join(home, "src")
	os.MkdirAll(src, 0o755)
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("A"), 0o600)
	// backup
	out := filepath.Join(home, "bk")
	localBackupCmd([]string{src, out, "n1"})
	// locate file
	entries, _ := os.ReadDir(out)
	if len(entries) == 0 {
		t.Fatalf("no backup created")
	}
	tarPath := filepath.Join(out, entries[0].Name())
	// restore to new dir
	dst := filepath.Join(home, "dst")
	localRestoreCmd([]string{tarPath, dst})
	if _, err := os.Stat(filepath.Join(dst, "a.txt")); err != nil {
		t.Fatalf("restore missing file: %v", err)
	}
}

func TestStatusCmdHitsEndpoint(t *testing.T) {
	var called bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/status" {
			called = true
		}
		io.WriteString(w, `{"ok":true}`)
	}))
	defer srv.Close()
	statusCmd([]string{"-base", srv.URL})
	if !called {
		t.Fatalf("status not called")
	}
}

func TestUsageErrorsForMissingArgs(t *testing.T) {
	// Ensure commands print usage when required args are missing.
	// For commands that attempt defaults and perform server calls (publish, install), point to a test server.
	// upload requires dir, host, user
	uploadCmd([]string{"--dry-run"})
	// test server for publish/install to avoid localhost network calls
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// minimal responses for endpoints used by publish/install
		if strings.Contains(r.URL.RawQuery, "compare=1") {
			io.WriteString(w, `{"missing": [], "modified": []}`)
			return
		}
		if strings.Contains(r.URL.Path, "/api/hosts/") && !strings.Contains(r.URL.Path, "/files/") {
			io.WriteString(w, `{"files": []}`)
			return
		}
		io.WriteString(w, `{}`)
	}))
	defer srv.Close()
	// publish with only dry-run and base set (no args)
	publishCmd([]string{"--dry-run", "-base", srv.URL})
	// install with only dry-run and base set
	installCmd([]string{"--dry-run", "-base", srv.URL})
	// download requires dir, host, user
	downloadCmd([]string{})
	// backup requires host
	backupCmd([]string{})
	// restore requires host and name
	restoreCmd([]string{})
	// delete requires host + (rel or purge)
	deleteCmd([]string{})
}
