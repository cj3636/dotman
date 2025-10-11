package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"DotMan/internal/config"
	"DotMan/internal/console"
	"DotMan/internal/storage"
)

// API implements the HTTP server + background tasks.
type API struct {
	Cfg     config.ServerConfig
	DataDir string
	Store   *storage.Store
	httpS   *http.Server
	quitCh  chan struct{}
	wg      sync.WaitGroup
	started time.Time
	ready   atomicBool
}

// atomicBool is a tiny atomic boolean wrapper.
type atomicBool struct{ v atomic.Int32 }

func (b *atomicBool) Store(x bool) {
	if x {
		b.v.Store(1)
	} else {
		b.v.Store(0)
	}
}
func (b *atomicBool) Load() bool { return b.v.Load() == 1 }

func New(cfg config.ServerConfig) *API {
	// Data directory now inferred from hostname; keep existing storage initializer minimal.
	exe, _ := os.Executable()
	base := filepath.Join(filepath.Dir(exe), "data")
	st := storage.New(base)
	a := &API{Cfg: cfg, Store: st, DataDir: base, quitCh: make(chan struct{}), started: time.Now()}
	a.ready.Store(true) // test/httptest mode readiness
	return a
}

func (a *API) authOK(r *http.Request) bool {
	if a.Cfg.Token == "" {
		return true
	}
	tok := r.Header.Get("X-Token")
	if tok == "" {
		q := r.URL.Query().Get("token")
		if q != "" {
			tok = q
		}
	}
	return tok == a.Cfg.Token
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (a *API) routes() http.Handler {
	mux := http.NewServeMux()
	wrap := func(h func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !a.authOK(r) {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("/api/hosts", wrap(a.handleHosts))
	mux.HandleFunc("/api/hosts/", wrap(a.handleHostSub))
	mux.HandleFunc("/api/purge", wrap(a.handlePurge))
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
		if !a.ready.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte("not-ready"))
			return
		}
		w.Write([]byte("ready"))
	})
	mux.HandleFunc("/api/status", wrap(a.handleStatus))
	return logging(mux)
}

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		console.Status(console.Info, "%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func (a *API) handlePurge(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	if r.URL.Query().Get("confirm") != "YES_ERASE_ALL" {
		writeJSON(w, 400, map[string]string{"error": "confirmation required ?confirm=YES_ERASE_ALL"})
		return
	}
	baseHosts := filepath.Join(a.DataDir, "hosts")
	baseBackups := filepath.Join(a.DataDir, "backups")
	_ = os.RemoveAll(baseHosts)
	_ = os.RemoveAll(baseBackups)
	writeJSON(w, 200, map[string]string{"status": "purged all"})
}

func (a *API) handleHosts(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		hosts, err := a.Store.ListHosts()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]any{"hosts": hosts})
		return
	}
	writeJSON(w, 405, map[string]string{"error": "method not allowed"})
}

// /api/hosts/{host}/...
func (a *API) handleHostSub(w http.ResponseWriter, r *http.Request) {
	// path after /api/hosts/
	rest := strings.TrimPrefix(r.URL.Path, "/api/hosts/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 {
		writeJSON(w, 400, map[string]string{"error": "missing host"})
		return
	}
	host := parts[0]
	if len(parts) == 1 {
		// operations on host base: purge (DELETE), backup list (GET ?backups=1), create backup (POST backup)
		if r.Method == http.MethodDelete {
			// purge host
			if r.URL.Query().Get("confirm") != "yes" {
				writeJSON(w, 400, map[string]string{"error": "confirmation required ?confirm=yes"})
				return
			}
			if err := a.Store.PurgeHost(host); err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]string{"status": "purged"})
			return
		}
		if r.Method == http.MethodGet && r.URL.Query().Get("backups") == "1" {
			bk, err := a.Store.ListBackups(host)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"backups": bk})
			return
		}
		if r.Method == http.MethodPost && r.URL.Query().Get("backup") == "1" {
			name, err := a.Store.BackupHost(host, a.Cfg.MaxBackups)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"backup": name})
			return
		}
		writeJSON(w, 404, map[string]string{"error": "unknown host operation"})
		return
	}
	// deeper
	sub := parts[1]
	switch sub {
	case "users":
		if len(parts) == 2 { // list users
			if r.Method != http.MethodGet {
				writeJSON(w, 405, map[string]string{"error": "method"})
				return
			}
			us, err := a.Store.ListUsers(host)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"users": us})
			return
		}
		if len(parts) >= 3 { // operations for user
			user := parts[2]
			if len(parts) == 3 { // list files
				if r.Method != http.MethodGet {
					writeJSON(w, 405, map[string]string{"error": "method"})
					return
				}
				files, err := a.Store.ListFiles(host, user)
				if err != nil {
					writeJSON(w, 500, map[string]string{"error": err.Error()})
					return
				}
				writeJSON(w, 200, map[string]any{"files": files})
				return
			}
			// deeper user path
			if parts[3] == "files" {
				if len(parts) == 4 && r.Method == http.MethodPost && r.URL.Query().Get("upload") == "1" {
					var body struct {
						Files []storage.FileData `json:"files"`
					}
					lim := a.Cfg.MaxRequestSize + 1024
					if lim <= 0 {
						lim = 1024
					}
					dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, lim))
					if err := dec.Decode(&body); err != nil {
						writeJSON(w, 400, map[string]string{"error": err.Error()})
						return
					}
					plan, err := a.validateAndNormalizeFiles(&body)
					if err != nil {
						writeJSON(w, 400, map[string]string{"error": err.Error()})
						return
					}
					if r.URL.Query().Get("dry_run") == "1" {
						writeJSON(w, 200, map[string]any{"dry_run": true, "plan": plan})
						return
					}
					if err := a.Store.PutFiles(host, user, body.Files); err != nil {
						writeJSON(w, 500, map[string]string{"error": err.Error()})
						return
					}
					writeJSON(w, 200, map[string]any{"status": "uploaded", "changed_files": plan["files"]})
					return
				}
				if len(parts) >= 5 && r.Method == http.MethodGet { // download file
					rel := strings.Join(parts[4:], "/")
					data, err := a.Store.GetFile(host, user, rel)
					if err != nil {
						if errors.Is(err, os.ErrNotExist) {
							writeJSON(w, 404, map[string]string{"error": "not found"})
							return
						}
						writeJSON(w, 500, map[string]string{"error": err.Error()})
						return
					}
					w.Header().Set("Content-Type", "application/octet-stream")
					w.Header().Set("X-Path", rel)
					w.Write(data)
					return
				}
				if len(parts) == 4 && r.Method == http.MethodPost && r.URL.Query().Get("compare") == "1" {
					// body: { files:[{path,sha256}] }
					var body struct {
						Files []storage.FileMeta `json:"files"`
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
						writeJSON(w, 400, map[string]string{"error": err.Error()})
						return
					}
					serverFiles, _ := a.Store.ListFiles(host, user)
					serverMap := map[string]string{}
					for _, f := range serverFiles {
						serverMap[f.Path] = f.SHA256
					}
					var missing, modified, extra []string
					clientSet := map[string]struct{}{}
					for _, cf := range body.Files {
						clientSet[cf.Path] = struct{}{}
						sha, ok := serverMap[cf.Path]
						if !ok {
							missing = append(missing, cf.Path)
							continue
						}
						if sha != cf.SHA256 {
							modified = append(modified, cf.Path)
						}
					}
					for p := range serverMap {
						if _, ok := clientSet[p]; !ok {
							extra = append(extra, p)
						}
					}
					writeJSON(w, 200, map[string]any{"missing": missing, "modified": modified, "extra": extra})
					return
				}
			}
		}
	case "backup":
		if r.Method == http.MethodPost && len(parts) == 2 { // create host backup
			name, err := a.Store.BackupHost(host, a.Cfg.MaxBackups)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]any{"backup": name})
			return
		}
	case "restore":
		if r.Method == http.MethodPost && len(parts) == 2 {
			var body struct {
				Name string `json:"name"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				writeJSON(w, 400, map[string]string{"error": err.Error()})
				return
			}
			if body.Name == "" {
				writeJSON(w, 400, map[string]string{"error": "missing name"})
				return
			}
			if err := a.Store.RestoreHost(host, body.Name, a.Cfg.MaxBackups); err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]string{"status": "restored"})
			return
		}
	case "delete":
		if r.Method == http.MethodDelete && len(parts) >= 3 { // delete relative path inside host
			rel := strings.Join(parts[2:], "/")
			if r.URL.Query().Get("confirm") != "yes" {
				writeJSON(w, 400, map[string]string{"error": "confirmation required ?confirm=yes"})
				return
			}
			if rel == "" {
				writeJSON(w, 400, map[string]string{"error": "empty rel"})
				return
			}
			if r.URL.Query().Get("dry_run") == "1" {
				writeJSON(w, 200, map[string]any{"dry_run": true, "would_delete": rel})
				return
			}
			if err := a.Store.DeletePath(host, filepath.FromSlash(rel)); err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, map[string]string{"status": "deleted"})
			return
		}
	}
	writeJSON(w, 404, map[string]string{"error": "not found"})
}

// handleStatus returns health & storage overview.
func (a *API) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method"})
		return
	}
	hosts, _ := a.Store.ListHosts()
	var totalFiles int
	var totalBytes int64
	var totalUsers int
	seenUsers := map[string]struct{}{}
	for _, h := range hosts {
		users, _ := a.Store.ListUsers(h)
		for _, u := range users {
			seenUsers[u] = struct{}{}
		}
		for _, u := range users {
			files, _ := a.Store.ListFiles(h, u)
			for _, f := range files {
				totalFiles++
				totalBytes += f.Size
			}
		}
	}
	for range seenUsers {
		totalUsers++
	}
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	writeJSON(w, 200, map[string]any{
		"ok":               true,
		"time":             time.Now().UTC().Format(time.RFC3339),
		"uptime_seconds":   int(time.Since(a.started).Seconds()),
		"hosts":            len(hosts),
		"users":            totalUsers,
		"files":            totalFiles,
		"disk_usage_bytes": totalBytes,
		"config": map[string]any{
			"port":                    a.Cfg.Port,
			"max_file_size_bytes":     a.Cfg.MaxFileSize,
			"max_request_size_bytes":  a.Cfg.MaxRequestSize,
			"backup_interval_seconds": func() int { d, _ := a.Cfg.BackupIntervalDuration(); return int(d.Seconds()) }(),
			"max_backups":             a.Cfg.MaxBackups,
			"newline_normalize":       true,
		},
		"memory_alloc_bytes": m.Alloc,
	})
}

// Start launches the HTTP server and background backup scheduler.
func (a *API) Start() error {
	addr := fmt.Sprintf(":%d", a.Cfg.Port)
	a.httpS = &http.Server{Addr: addr, Handler: a.routes()}
	console.Status(console.Info, "listening on %s", addr)
	// mark ready just before entering ListenAndServe loop (routes initialized)
	a.ready.Store(true)
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		d, _ := a.Cfg.BackupIntervalDuration()
		ticker := time.NewTicker(d)
		for {
			select {
			case <-ticker.C:
				a.backupAll()
			case <-a.quitCh:
				return
			}
		}
	}()
	return a.httpS.ListenAndServe()
}

func (a *API) backupAll() {
	hosts, err := a.Store.ListHosts()
	if err != nil {
		console.Status(console.Warn, "backup list hosts error: %v", err)
		return
	}
	for _, h := range hosts {
		if _, err := a.Store.BackupHost(h, a.Cfg.MaxBackups); err != nil {
			console.Status(console.Warn, "backup %s error: %v", h, err)
		} else {
			console.Status(console.Info, "backup created for %s", h)
		}
	}
}

// Shutdown stops background tasks and the server.
func (a *API) Shutdown() {
	close(a.quitCh)
	if a.httpS != nil {
		_ = a.httpS.Close()
	}
	a.wg.Wait()
}

// validateAndNormalizeFiles enforces size limits & newline normalization.
func (a *API) validateAndNormalizeFiles(body *struct {
	Files []storage.FileData `json:"files"`
}) (map[string]any, error) {
	var total int64
	for i, f := range body.Files {
		if f.Path == "" {
			return nil, fmt.Errorf("empty path at index %d", i)
		}
		if strings.Contains(f.Path, "..") {
			return nil, fmt.Errorf("invalid path: %s", f.Path)
		}
		// If JSON transported raw bytes not base64, ensure length.
		if a.Cfg.MaxFileSize > 0 && int64(len(f.Content)) > a.Cfg.MaxFileSize {
			return nil, fmt.Errorf("file %s exceeds max file size", f.Path)
		}
		total += int64(len(f.Content))
		// Always normalize to LF for text content
		body.Files[i].Content = storage.NormalizeNewlines(f.Content)
	}
	if a.Cfg.MaxRequestSize > 0 && total > a.Cfg.MaxRequestSize {
		return nil, fmt.Errorf("request size exceeds limit")
	}
	return map[string]any{"files": len(body.Files), "total_bytes": total}, nil
}
