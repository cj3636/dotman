package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"DotMan/internal/config"
	"DotMan/internal/storage"
)

type apiTestEnv struct {
	API *API
	Srv *httptest.Server
}

func newAPI(t *testing.T, withToken bool) apiTestEnv {
	cfg := config.Default()
	cfg.DataDir = t.TempDir()
	cfg.BackupInterval = 0 // disable ticker interplay
	if withToken {
		cfg.Token = "secret"
	}
	api := New(cfg)
	ts := httptest.NewServer(api.routes())
	t.Cleanup(ts.Close)
	return apiTestEnv{API: api, Srv: ts}
}

func doJSON(t *testing.T, method, url, token string, body any) (int, map[string]any) {
	var rdr io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rdr = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, rdr)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("http error: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestAuthEnforced(t *testing.T) {
	te := newAPI(t, true)
	code, out := doJSON(t, http.MethodGet, te.Srv.URL+"/api/hosts", "", nil)
	if code != http.StatusUnauthorized || out["error"] == nil {
		t.Fatalf("expected unauthorized: %v %v", code, out)
	}
	code, _ = doJSON(t, http.MethodGet, te.Srv.URL+"/api/hosts", "secret", nil)
	if code != 200 {
		t.Fatalf("expected ok")
	}
}

func TestUploadListDownloadCompareDeleteBackupRestorePurge(t *testing.T) {
	te := newAPI(t, false)
	base := te.Srv.URL
	// upload two files (one nested) with CRLF to test normalization
	body := map[string]any{"files": []storage.FileData{{Path: ".zshrc", Content: []byte("LINE1\r\nLINE2\r\n")}, {Path: ".oh/conf.txt", Content: []byte("A\rB\r")}}}
	code, out := doJSON(t, http.MethodPost, base+"/api/hosts/h1/users/root/files?upload=1", "", body)
	if code != 200 {
		t.Fatalf("upload code %d: %v", code, out)
	}
	// list hosts
	code, out = doJSON(t, http.MethodGet, base+"/api/hosts", "", nil)
	if code != 200 || len(out["hosts"].([]any)) != 1 {
		t.Fatalf("list hosts failed: %v", out)
	}
	// list users
	code, out = doJSON(t, http.MethodGet, base+"/api/hosts/h1/users", "", nil)
	if code != 200 || len(out["users"].([]any)) != 1 {
		t.Fatalf("list users failed: %v", out)
	}
	// list files
	code, out = doJSON(t, http.MethodGet, base+"/api/hosts/h1/users/root", "", nil)
	if code != 200 {
		t.Fatalf("list files failed: %v", out)
	}
	files := out["files"].([]any)
	if len(files) != 2 {
		t.Fatalf("expected 2 files")
	}
	// download one file and confirm newline normalized to LF only
	resp, err := http.Get(base + "/api/hosts/h1/users/root/files/.zshrc")
	if err != nil {
		t.Fatal(err)
	}
	bts, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(bts) != "LINE1\nLINE2\n" {
		t.Fatalf("newline normalization failed: %q", string(bts))
	}
	// compare with client snapshot (unchanged)
	// build map from listing (order not guaranteed)
	shaMap := map[string]string{}
	for _, it := range files {
		m := it.(map[string]any)
		shaMap[m["path"].(string)] = m["sha256"].(string)
	}
	clientMeta := []storage.FileMeta{{Path: ".zshrc", SHA256: shaMap[".zshrc"]}, {Path: ".oh/conf.txt", SHA256: shaMap[".oh/conf.txt"]}}
	code, out = doJSON(t, http.MethodPost, base+"/api/hosts/h1/users/root/files?compare=1", "", map[string]any{"files": clientMeta})
	if code != 200 {
		t.Fatalf("compare failed")
	}
	// Because server normalizes CRLF/CR to LF, uploaded SHA may differ; expect modified empty because we used server-provided SHA values.
	if v, ok := out["missing"]; ok && v != nil {
		if arr, ok2 := v.([]any); ok2 && len(arr) != 0 {
			t.Fatalf("expected missing empty: %v", out)
		}
	}
	if v, ok := out["modified"]; ok && v != nil {
		if arr, ok2 := v.([]any); ok2 && len(arr) != 0 {
			t.Fatalf("expected modified empty; got %v", arr)
		}
	}
	// delete dry run
	code, out = doJSON(t, http.MethodDelete, base+"/api/hosts/h1/delete/"+filepath.ToSlash(storage.UserBaseRelative("root"))+"/.oh/conf.txt?confirm=yes&dry_run=1", "", nil)
	if code != 200 || out["dry_run"].(bool) != true {
		t.Fatalf("dry run delete failed: %v", out)
	}
	// real delete
	code, out = doJSON(t, http.MethodDelete, base+"/api/hosts/h1/delete/"+filepath.ToSlash(storage.UserBaseRelative("root"))+"/.oh/conf.txt?confirm=yes", "", nil)
	if code != 200 {
		t.Fatalf("delete failed: %v", out)
	}
	// optionally attempt list backups - ignore error (directory may not exist yet)
	_, _ = doJSON(t, http.MethodGet, base+"/api/hosts/h1?backups=1", "", nil)
	// create backup
	code, out = doJSON(t, http.MethodPost, base+"/api/hosts/h1?backup=1", "", nil)
	if code != 200 {
		t.Fatalf("backup create failed: %v", out)
	}
	name := out["backup"].(string)
	// restore (should succeed even though no change)
	code, out = doJSON(t, http.MethodPost, base+"/api/hosts/h1/restore", "", map[string]string{"name": name})
	if code != 200 {
		t.Fatalf("restore failed: %v", out)
	}
	// purge host
	code, out = doJSON(t, http.MethodDelete, base+"/api/hosts/h1?confirm=yes", "", nil)
	if code != 200 {
		t.Fatalf("purge host failed: %v", out)
	}
	// create a new host quick & test /api/purge all
	_, _ = doJSON(t, http.MethodPost, base+"/api/hosts/hx?backup=1", "", nil) // will fail but ensure hosts dir exists
	code, out = doJSON(t, http.MethodDelete, base+"/api/purge?confirm=YES_ERASE_ALL", "", nil)
	if code != 200 {
		t.Fatalf("purge all failed: %v", out)
	}
}

func TestRequestSizeLimitAndInvalidPath(t *testing.T) {
	te := newAPI(t, false)
	te.API.Cfg.MaxFileSizeBytes = 10
	te.API.Cfg.MaxRequestSizeBytes = 15
	// file exceeding per-file size
	big := bytes.Repeat([]byte("a"), 20)
	code, out := doJSON(t, http.MethodPost, te.Srv.URL+"/api/hosts/h/users/root/files?upload=1", "", map[string]any{"files": []storage.FileData{{Path: "f1", Content: big}}})
	if code != 400 || out["error"] == nil {
		t.Fatalf("expected file size error: %v", out)
	}
	// multiple small files exceeding aggregate
	files := []storage.FileData{{Path: "a", Content: []byte("12345678")}, {Path: "b", Content: []byte("12345678")}} // 16 bytes > 15 limit
	code, out = doJSON(t, http.MethodPost, te.Srv.URL+"/api/hosts/h/users/root/files?upload=1", "", map[string]any{"files": files})
	if code != 400 || out["error"] == nil {
		t.Fatalf("expected request size error (got %d): %v", code, out)
	}
	// invalid path with '..'
	code, out = doJSON(t, http.MethodPost, te.Srv.URL+"/api/hosts/h/users/root/files?upload=1", "", map[string]any{"files": []storage.FileData{{Path: "../bad", Content: []byte("x")}}})
	if code != 400 || out["error"] == nil {
		t.Fatalf("expected invalid path error")
	}
}

func TestReadinessEndpoint(t *testing.T) {
	te := newAPI(t, false)
	resp, err := http.Get(te.Srv.URL + "/ready")
	if err != nil {
		t.Fatalf("get ready: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected ready 200 got %d", resp.StatusCode)
	}
}

func TestInvalidTokenOnProtectedEndpoint(t *testing.T) {
	te := newAPI(t, true)
	code, _ := doJSON(t, http.MethodGet, te.Srv.URL+"/api/hosts", "wrong", nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong token got %d", code)
	}
}
