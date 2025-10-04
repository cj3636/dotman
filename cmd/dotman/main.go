// collectLocalPatterns scans only the files/dirs in patterns, with progress output
func collectLocalPatterns(dir string, patterns []string) []storage.FileMeta {
       var out []storage.FileMeta
       dir = filepath.Clean(dir)
       var totalFiles int
       var totalSize int64
       for _, pat := range patterns {
	       fullPath := filepath.Join(dir, pat)
	       info, err := os.Lstat(fullPath)
	       if err != nil {
		       console.PrintWarn(fmt.Sprintf("Pattern not found: %s", pat))
		       continue
	       }
	       if info.IsDir() {
		       filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
			       if err != nil || info.IsDir() {
				       return nil
			       }
			       rel, _ := filepath.Rel(dir, path)
			       sha, _ := fileHash(path)
			       out = append(out, storage.FileMeta{Path: filepath.ToSlash(rel), Size: info.Size(), SHA256: sha})
			       totalFiles++
			       totalSize += info.Size()
			       console.PrintInfo(fmt.Sprintf("Scanning: %s (%d bytes)", rel, info.Size()))
			       console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
			       return nil
		       })
	       } else {
		       rel, _ := filepath.Rel(dir, fullPath)
		       sha, _ := fileHash(fullPath)
		       out = append(out, storage.FileMeta{Path: filepath.ToSlash(rel), Size: info.Size(), SHA256: sha})
		       totalFiles++
		       totalSize += info.Size()
		       console.PrintInfo(fmt.Sprintf("Scanning: %s (%d bytes)", rel, info.Size()))
		       console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
	       }
       }
       return out
}

// gatherUploadPatterns scans only the files/dirs in patterns, with progress output
func gatherUploadPatterns(dir string, patterns []string) []storage.FileData {
       var out []storage.FileData
       dir = filepath.Clean(dir)
       var totalFiles int
       var totalSize int64
       for _, pat := range patterns {
	       fullPath := filepath.Join(dir, pat)
	       info, err := os.Lstat(fullPath)
	       if err != nil {
		       continue
	       }
	       if info.IsDir() {
		       filepath.Walk(fullPath, func(path string, info os.FileInfo, err error) error {
			       if err != nil || info.IsDir() {
				       return nil
			       }
			       rel, _ := filepath.Rel(dir, path)
			       b, err := os.ReadFile(path)
			       if err != nil {
				       return nil
			       }
			       out = append(out, storage.FileData{Path: filepath.ToSlash(rel), Content: b})
			       totalFiles++
			       totalSize += info.Size()
			       console.PrintInfo(fmt.Sprintf("Preparing: %s (%d bytes)", rel, info.Size()))
			       console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
			       return nil
		       })
	       } else {
		       rel, _ := filepath.Rel(dir, fullPath)
		       b, err := os.ReadFile(fullPath)
		       if err != nil {
			       continue
		       }
		       out = append(out, storage.FileData{Path: filepath.ToSlash(rel), Content: b})
		       totalFiles++
		       totalSize += info.Size()
		       console.PrintInfo(fmt.Sprintf("Preparing: %s (%d bytes)", rel, info.Size()))
		       console.PrintInfo(fmt.Sprintf("Running total: %d files, %d bytes", totalFiles, totalSize))
	       }
       }
       return out
}
package main

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"DotMan/internal/config"
	"DotMan/internal/console"
	"DotMan/internal/server"
	"DotMan/internal/storage"
)

const defaultBase = "http://localhost:8787"

// resolveBaseToken chooses (precedence): explicit flag/env > stored creds > defaultBase
func resolveBaseToken(baseFlag, tokenFlag string) (string, string) {
	base := baseFlag
	if base == "" {
		base = defaultBase
	}
	tok := tokenFlag
	if tok == "" { // try stored
		if a, err := loadAuth(); err == nil {
			if tokenFlag == "" { // still empty
				tok = a.Token
			}
			// only override base if user didn't explicitly set a custom (we can't know; use heuristic on defaultBase or empty)
			if baseFlag == "" || baseFlag == defaultBase {
				base = a.BaseURL
			}
		}
	}
	return base, tok
}

// ------------------- List ---------------------------------------------------
func listCmd(args []string) {
	fs := flag.NewFlagSet("list", flag.ExitOnError)
	host := fs.String("host", "", "hostname")
	user := fs.String("user", "", "username")
	base := fs.String("base", defaultBase, "server base URL")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" { // list hosts
		res := getJSON(b+"/api/hosts", t)
		pretty(res)
		return
	}
	if *user == "" { // list users
		res := getJSON(fmt.Sprintf("%s/api/hosts/%s/users", b, *host), t)
		pretty(res)
		return
	}
	res := getJSON(fmt.Sprintf("%s/api/hosts/%s/users/%s", b, *host, *user), t)
	pretty(res)
}

// ------------------- Compare ------------------------------------------------
func compareCmd(args []string) {
	fs := flag.NewFlagSet("compare", flag.ExitOnError)
	host := fs.String("host", "", "hostname")
	user := fs.String("user", "", "username")
	dir := fs.String("dir", "", "local directory")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" || *user == "" || *dir == "" {
		console.PrintFail("missing flags")
		return
	}
	clientFiles := collectLocal(*dir)
	payload := map[string]any{"files": clientFiles}
	var buf strings.Builder
	json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?compare=1", b, *host, *user)
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(buf.String()))
	if t != "" {
		req.Header.Set("X-Token", t)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		return
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}

// ------------------- Upload -------------------------------------------------
func uploadCmd(args []string) {
	fs := flag.NewFlagSet("upload", flag.ExitOnError)
	host := fs.String("host", "", "hostname")
	user := fs.String("user", "", "username")
	dir := fs.String("dir", "", "local directory (required)")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	dry := fs.Bool("dry-run", false, "dry run")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" || *user == "" || *dir == "" {
		console.PrintFail("missing flags: -host, -user, and -dir are required for upload")
		return
	}
	files := gatherUpload(*dir)
	if len(files) == 0 {
		console.PrintWarn("no files found in directory: " + *dir)
		return
	}
	payload := map[string]any{"files": files}
	var buf strings.Builder
	json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?upload=1", b, *host, *user)
	if *dry {
		url += "&dry_run=1"
	}
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(buf.String()))
	if t != "" {
		req.Header.Set("X-Token", t)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		return
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}

// ------------------- Publish (smart upload) ---------------------------------
func publishCmd(args []string) {
	fs := flag.NewFlagSet("publish", flag.ExitOnError)
	host := fs.String("host", "", "hostname (default: current host)")
	user := fs.String("user", "", "username (default: all config users)")
	dir := fs.String("dir", "", "local directory (default: /root or /home/<user>)")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	dry := fs.Bool("dry-run", false, "dry run")
	all := fs.Bool("all", false, "upload all files, not just include_patterns")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	cfg := loadConfig("dotman.json")
	h := *host
	if h == "" {
		hn, err := os.Hostname()
		if err != nil {
			console.PrintFail("could not determine hostname")
			return
		}
		h = hn
	}
	users := []string{}
	if *user != "" {
		users = []string{*user}
	} else {
		users = cfg.HostUsers
	}
	for _, u := range users {
		var baseDir string
		if *dir != "" {
			baseDir = *dir
		} else if u == "root" {
			baseDir = "/root"
		} else {
			baseDir = filepath.Join("/home", u)
		}
		console.PrintInfo(fmt.Sprintf("Publishing for user %s from %s", u, baseDir))
			   // Only scan/include patterns, much faster
			   localFiles := collectLocalPatterns(baseDir, cfg.IncludePatterns)
			   if len(localFiles) == 0 {
				   console.PrintWarn("No files matched for user " + u)
				   continue
			   }
			   cmp := doCompare(b, t, h, u, localFiles)
			   obj, _ := cmp.(map[string]any)
			   missing := toStringSlice(obj["missing"])
			   modified := toStringSlice(obj["modified"])
			   need := map[string]struct{}{}
			   for _, p := range append(missing, modified...) {
				   need[p] = struct{}{}
			   }
			   // Only prepare upload for needed files
			   var upload []storage.FileData
			   for _, f := range gatherUploadPatterns(baseDir, cfg.IncludePatterns) {
				   if _, ok := need[f.Path]; ok {
					   upload = append(upload, f)
				   }
			   }
			   if len(upload) == 0 {
				   console.PrintInfo("nothing to publish for user " + u)
				   continue
			   }
			   var totalSize int64
			   for _, f := range upload {
				   totalSize += int64(len(f.Content))
			   }
			   console.PrintInfo(fmt.Sprintf("Uploading %d files for %s (total size: %d bytes)...", len(upload), u, totalSize))
			   payload := map[string]any{"files": upload}
			   var buf strings.Builder
			   json.NewEncoder(&buf).Encode(payload)
			   url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?upload=1", b, h, u)
		if *dry {
			url += "&dry_run=1"
		}
		req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(buf.String()))
		if t != "" {
			req.Header.Set("X-Token", t)
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			console.PrintFail(err.Error())
			continue
		}
		defer resp.Body.Close()
		var out any
		json.NewDecoder(resp.Body).Decode(&out)
		pretty(out)
	}
}

// ------------------- Install (smart download) -------------------------------
func installCmd(args []string) {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	host := fs.String("host", "", "hostname (default: current host)")
	user := fs.String("user", "", "username (default: all config users)")
	dir := fs.String("dir", "", "local directory (default: /root or /home/<user>)")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	dry := fs.Bool("dry-run", false, "dry run (show plan only)")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	cfg := loadConfig("dotman.json")
	h := *host
	if h == "" {
		hn, err := os.Hostname()
		if err != nil {
			console.PrintFail("could not determine hostname")
			return
		}
		h = hn
	}
	users := []string{}
	if *user != "" {
		users = []string{*user}
	} else {
		users = cfg.HostUsers
	}
	for _, u := range users {
		var baseDir string
		if *dir != "" {
			baseDir = *dir
		} else if u == "root" {
			baseDir = "/root"
		} else {
			baseDir = filepath.Join("/home", u)
		}
		console.PrintInfo(fmt.Sprintf("Installing for user %s to %s", u, baseDir))
		meta := getJSON(fmt.Sprintf("%s/api/hosts/%s/users/%s", b, h, u), t)
		m := meta.(map[string]any)
		arr, _ := m["files"].([]any)
		var toDownload []map[string]string
		for _, it := range arr {
			fo := it.(map[string]any)
			path := fo["path"].(string)
			sha := fo["sha256"].(string)
			toDownload = append(toDownload, map[string]string{"path": path, "sha256": sha})
		}
		if *dry {
			pretty(map[string]any{"dry_run": true, "will_download": toDownload, "count": len(toDownload)})
			continue
		}
		for _, item := range toDownload {
			path := item["path"]
			url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files/%s", b, h, u, path)
			req, _ := http.NewRequest(http.MethodGet, url, nil)
			if t != "" {
				req.Header.Set("X-Token", t)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				console.PrintWarn(err.Error())
				continue
			}
			bts, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			localPath := filepath.Join(baseDir, path)
			os.MkdirAll(filepath.Dir(localPath), 0o755)
			os.WriteFile(localPath, bts, 0o600)
			console.PrintOK("installed " + path)
		}
	}
}

// filterByPatternsMeta filters FileMeta by include_patterns (exact match, top-level only)
func filterByPatternsMeta(files []storage.FileMeta, patterns []string) []storage.FileMeta {
	keep := map[string]struct{}{}
	for _, p := range patterns {
		keep[p] = struct{}{}
	}
	var out []storage.FileMeta
	for _, f := range files {
		// only match top-level files/dirs
		if _, ok := keep[strings.SplitN(f.Path, "/", 2)[0]]; ok {
			out = append(out, f)
		}
	}
	return out
}

// ------------------- Download ----------------------------------------------
func downloadCmd(args []string) {
	fs := flag.NewFlagSet("download", flag.ExitOnError)
	host := fs.String("host", "", "hostname")
	user := fs.String("user", "", "username")
	dir := fs.String("dir", "", "local dir to save (required)")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" || *user == "" || *dir == "" {
		console.PrintFail("missing flags: -host, -user, and -dir are required for download")
		return
	}
	// list remote files then download sequentially
	meta := getJSON(fmt.Sprintf("%s/api/hosts/%s/users/%s", b, *host, *user), t)
	m := meta.(map[string]any)
	arr, _ := m["files"].([]any)
	if len(arr) == 0 {
		console.PrintWarn("no files found for user: " + *user)
		return
	}
	for _, it := range arr {
		obj := it.(map[string]any)
		path := obj["path"].(string)
		url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files/%s", b, *host, *user, path)
		req, _ := http.NewRequest(http.MethodGet, url, nil)
		if t != "" {
			req.Header.Set("X-Token", t)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			console.PrintWarn(err.Error())
			continue
		}
		bts, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		localPath := filepath.Join(*dir, path)
		os.MkdirAll(filepath.Dir(localPath), 0o755)
		os.WriteFile(localPath, bts, 0o600)
		console.PrintOK("downloaded " + path)
	}
}

// ------------------- Backup -------------------------------------------------
func backupCmd(args []string) {
	fs := flag.NewFlagSet("backup", flag.ExitOnError)
	host := fs.String("host", "", "host")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" {
		console.PrintFail("missing -host")
		return
	}
	res := postEmpty(fmt.Sprintf("%s/api/hosts/%s?backup=1", b, *host), t)
	pretty(res)
}

// ------------------- Restore ------------------------------------------------
func restoreCmd(args []string) {
	fs := flag.NewFlagSet("restore", flag.ExitOnError)
	host := fs.String("host", "", "host")
	name := fs.String("name", "", "backup name")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" || *name == "" {
		console.PrintFail("missing flags")
		return
	}
	payload := map[string]string{"name": *name}
	var buf strings.Builder
	json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/restore", b, *host)
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(buf.String()))
	if t != "" {
		req.Header.Set("X-Token", t)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		return
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}

// ------------------- Delete -------------------------------------------------
func deleteCmd(args []string) {
	fs := flag.NewFlagSet("delete", flag.ExitOnError)
	host := fs.String("host", "", "host")
	rel := fs.String("rel", "", "relative path (optional)")
	purge := fs.Bool("purge", false, "purge entire host")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	dry := fs.Bool("dry-run", false, "dry run")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if *host == "" {
		console.PrintFail("missing -host")
		return
	}
	var url string
	if *purge {
		url = fmt.Sprintf("%s/api/hosts/%s?confirm=yes", b, *host)
	} else if *rel != "" {
		url = fmt.Sprintf("%s/api/hosts/%s/delete/%s?confirm=yes", b, *host, *rel)
	} else {
		console.PrintFail("need -rel or --purge")
		return
	}
	if *dry {
		if strings.Contains(url, "?") {
			url += "&dry_run=1"
		} else {
			url += "?dry_run=1"
		}
	}
	req, _ := http.NewRequest(http.MethodDelete, url, nil)
	if t != "" {
		req.Header.Set("X-Token", t)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		return
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}

// ------------------- Purge All ----------------------------------------------
func purgeAllCmd(args []string) {
	fs := flag.NewFlagSet("purge-all", flag.ExitOnError)
	confirm := fs.Bool("confirm", false, "confirm purge all data")
	base := fs.String("base", defaultBase, "base url")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	if !*confirm {
		console.PrintFail("must pass -confirm to proceed")
		return
	}
	url := fmt.Sprintf("%s/api/purge?confirm=YES_ERASE_ALL", b)
	req, _ := http.NewRequest(http.MethodDelete, url, nil)
	if t != "" {
		req.Header.Set("X-Token", t)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		return
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}

// ------------------- Local Backup/Restore ----------------------------------
func localBackupCmd(args []string) {
	fs := flag.NewFlagSet("local-backup", flag.ExitOnError)
	dir := fs.String("dir", "", "directory to backup")
	outDir := fs.String("out", "dotman-local-backups", "output directory")
	name := fs.String("name", "", "optional name")
	noCompress := fs.Bool("no-compress", false, "disable gzip compression")
	fs.Parse(args)
	if *dir == "" {
		console.PrintFail("-dir required")
		return
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		console.PrintFail(err.Error())
		return
	}
	stamp := time.Now().Format("20060102-150405")
	fname := *name
	if fname == "" {
		fname = stamp
	}
	if *noCompress {
		fname += ".tar"
	} else {
		fname += ".tar.gz"
	}
	fpath := filepath.Join(*outDir, fname)
	if err := makeTar(*dir, fpath, !*noCompress); err != nil {
		console.PrintFail(err.Error())
		return
	}
	console.PrintOK("local backup created: " + fpath)
}

func localRestoreCmd(args []string) {
	fs := flag.NewFlagSet("local-restore", flag.ExitOnError)
	file := fs.String("file", "", "backup file (.tar or .tar.gz)")
	target := fs.String("dir", "", "target directory")
	backupExisting := fs.Bool("backup-existing", true, "backup existing dir before restore")
	fs.Parse(args)
	if *file == "" || *target == "" {
		console.PrintFail("-file and -dir required")
		return
	}
	if *backupExisting {
		if _, err := os.Stat(*target); err == nil { // exists
			_ = os.MkdirAll("dotman-local-pre", 0o755)
			pre := filepath.Join("dotman-local-pre", filepath.Base(*target)+"-"+time.Now().Format("20060102-150405")+".tar.gz")
			_ = makeTar(*target, pre, true)
			console.PrintInfo("existing directory backed up to " + pre)
		}
	}
	if err := extractTar(*file, *target); err != nil {
		console.PrintFail(err.Error())
		return
	}
	console.PrintOK("local restore complete")
}

// ------------------- Helpers ------------------------------------------------
func getJSON(url, token string) any {
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func postEmpty(url, token string) any {
	req, _ := http.NewRequest(http.MethodPost, url, nil)
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func pretty(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

// collectLocal builds FileMeta list for compare
func collectLocal(dir string) []storage.FileMeta {
	var out []storage.FileMeta
	dir = filepath.Clean(dir)
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		sha, _ := fileHash(path)
		out = append(out, storage.FileMeta{Path: filepath.ToSlash(rel), Size: info.Size(), SHA256: sha})
		return nil
	})
	return out
}

func gatherUpload(dir string) []storage.FileData {
	var out []storage.FileData
	dir = filepath.Clean(dir)
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		b, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		out = append(out, storage.FileData{Path: filepath.ToSlash(rel), Content: b})
		return nil
	})
	return out
}

func fileHash(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func doCompare(base, token, host, user string, client []storage.FileMeta) any {
	payload := map[string]any{"files": client}
	var buf strings.Builder
	json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?compare=1", base, host, user)
	req, _ := http.NewRequest(http.MethodPost, url, strings.NewReader(buf.String()))
	if token != "" {
		req.Header.Set("X-Token", token)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		console.PrintFail(err.Error())
		os.Exit(1)
	}
	defer resp.Body.Close()
	var out any
	json.NewDecoder(resp.Body).Decode(&out)
	return out
}

func toStringSlice(v any) []string {
	if v == nil {
		return nil
	}
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, e := range arr {
		if s, ok := e.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// makeTar creates tar (optionally gz) of src dir
func makeTar(src, dst string, compress bool) error {
	src = filepath.Clean(src)
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	var w io.WriteCloser = f
	var gw *gzip.Writer
	if compress {
		gw = gzip.NewWriter(f)
		w = gw
	}
	defer func() {
		if gw != nil {
			_ = gw.Close()
		}
		_ = f.Close()
	}()
	tw := tar.NewWriter(w)
	defer tw.Close()
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		if rel == "." {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			fp, err := os.Open(path)
			if err != nil {
				return err
			}
			if _, err := io.Copy(tw, fp); err != nil {
				fp.Close()
				return err
			}
			fp.Close()
		}
		return nil
	})
}

func extractTar(src, target string) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	var r io.Reader = f
	if strings.HasSuffix(src, ".gz") {
		gr, err := gzip.NewReader(f)
		if err != nil {
			return err
		}
		defer gr.Close()
		r = gr
	}
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		p := filepath.Join(target, hdr.Name)
		if !strings.HasPrefix(filepath.Clean(p), filepath.Clean(target)) {
			return fmt.Errorf("unsafe path: %s", hdr.Name)
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(p, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, hdr.FileInfo().Mode())
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		}
	}
	return nil
}

// loadConfig was omitted in earlier refactor; reintroduce.
func loadConfig(path string) config.Config {
	cfg, err := config.Load(path)
	if err != nil {
		console.PrintFail(fmt.Sprintf("config error: %v", err))
		os.Exit(1)
	}
	return cfg
}

func loginCmd(args []string) {
	fs := flag.NewFlagSet("login", flag.ExitOnError)
	base := fs.String("base", "", "server base URL (e.g. http://host:8787)")
	token := fs.String("token", "", "auth token (optional)")
	fs.Parse(args)
	b := strings.TrimSpace(*base)
	if b == "" {
		console.PrintFail("-base required")
		return
	}
	if *token == "" { // prompt for token (not hidden for simplicity)
		fmt.Print("Enter token (leave empty for none): ")
		var inp string
		_, _ = fmt.Scanln(&inp)
		*token = strings.TrimSpace(inp)
	}
	a := clientAuth{BaseURL: b, Token: *token, SavedAt: time.Now()}
	if err := saveAuth(a); err != nil {
		console.PrintFail(err.Error())
		return
	}
	console.PrintOK("credentials saved for " + b)
}

func logoutCmd(args []string) {
	if err := deleteAuth(); err != nil {
		console.PrintWarn(fmt.Sprintf("no stored credentials or error: %v", err))
		return
	}
	console.PrintOK("stored credentials removed")
}

func authInfoCmd() {
	a, err := loadAuth()
	if err != nil {
		console.PrintWarn(fmt.Sprintf("no stored credentials (%v)", err))
		return
	}
	mask := a.Token
	if len(mask) > 6 {
		mask = mask[:3] + "..." + mask[len(mask)-3:]
	}
	pretty(map[string]any{"base": a.BaseURL, "token": mask, "saved_at": a.SavedAt.Format(time.RFC3339)})
}

// simple local publish/install pseudo-commands could be added here
// but minimal viable features implemented per request.

// ------------------- Main Entrypoint ---------------------------------------
func main() {
	usage := func() {
		fmt.Println("DotMan: dotfile manager and server")
		fmt.Println("Usage: dotman <command> [options]")
		fmt.Println("Commands:")
		fmt.Println("  serve           Start the DotMan server")
		fmt.Println("  list            List hosts/users/files")
		fmt.Println("  compare         Compare local files to server")
		fmt.Println("  upload          Upload files to server")
		fmt.Println("  publish         Smart upload (only changed/missing)")
		fmt.Println("  install         Smart download (install dotfiles)")
		fmt.Println("  download        Download all files for a user")
		fmt.Println("  backup          Trigger server backup")
		fmt.Println("  restore         Restore server backup")
		fmt.Println("  delete          Delete file or purge host")
		fmt.Println("  purge-all       Purge all server data (danger!)")
		fmt.Println("  local-backup    Create local tar(.gz) backup")
		fmt.Println("  local-restore   Restore from local backup")
		fmt.Println("  login           Store server credentials")
		fmt.Println("  logout          Remove stored credentials")
		fmt.Println("  auth-info       Show stored credentials")
		fmt.Println("  help            Show this help message")
		fmt.Println("  status          Query server status")
		fmt.Println("  (any command) -h or --help for details")
	}

	if len(os.Args) < 2 || os.Args[1] == "help" || os.Args[1] == "--help" || os.Args[1] == "-h" {
		usage()
		os.Exit(0)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	switch cmd {
	case "serve":
		serveCmd(args)
	case "list":
		listCmd(args)
	case "compare":
		compareCmd(args)
	case "upload":
		uploadCmd(args)
	case "publish":
		publishCmd(args)
	case "install":
		installCmd(args)
	case "download":
		downloadCmd(args)
	case "backup":
		backupCmd(args)
	case "restore":
		restoreCmd(args)
	case "delete":
		deleteCmd(args)
	case "purge-all":
		purgeAllCmd(args)
	case "local-backup":
		localBackupCmd(args)
	case "local-restore":
		localRestoreCmd(args)
	case "login":
		loginCmd(args)
	case "logout":
		logoutCmd(args)
	case "auth-info":
		authInfoCmd()
	case "status":
		statusCmd(args)
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}

// serveCmd starts the DotMan server
func serveCmd(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	configPath := fs.String("config", "dotman.json", "config file path")
	fs.Parse(args)
	cfg := loadConfig(*configPath)
	api := server.New(cfg)
	if err := api.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

// statusCmd queries the server status endpoint
func statusCmd(args []string) {
	fs := flag.NewFlagSet("status", flag.ExitOnError)
	base := fs.String("base", defaultBase, "server base URL")
	token := fs.String("token", os.Getenv("DOTMAN_TOKEN"), "token")
	fs.Parse(args)
	b, t := resolveBaseToken(*base, *token)
	res := getJSON(b+"/api/status", t)
	pretty(res)
}
