package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"DotMan/internal/console"
	"DotMan/internal/storage"
)

func publishCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("publish", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) hostname")
	legacyUser := fs.String("user", "", "(deprecated) username")
	legacyDir := fs.String("dir", "", "(deprecated) local directory")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	legacyDry := fs.Bool("dry-run", false, "dry run")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("publish")
		return
	}
	_ = fs.Parse(args)
	pos := fs.Args()
	var dir, host, user string
	if len(pos) > 0 {
		dir = pos[0]
	}
	if len(pos) > 1 {
		host = pos[1]
	}
	if len(pos) > 2 {
		user = pos[2]
	}
	if host == "" {
		host = *legacyHost
	}
	if user == "" {
		user = *legacyUser
	}
	if dir == "" {
		dir = *legacyDir
	}
	baseIn := globals.Base
	if baseIn == "" {
		baseIn = *legacyBase
	}
	tokenIn := globals.Token
	if tokenIn == "" {
		tokenIn = *legacyToken
	}
	b, t := resolveBaseToken(baseIn, tokenIn)

	include := []string{".zshrc", ".nanorc", ".oh-my-zsh"}
	h := host
	if h == "" {
		hn, err := os.Hostname()
		if err != nil {
			console.PrintFail("could not determine hostname")
			return
		}
		h = hn
	}
	var users []string
	if user != "" {
		users = []string{user}
	} else {
		u, _ := os.UserHomeDir()
		base := filepath.Base(u)
		if base == "" {
			base = "root"
		}
		users = []string{base}
	}
	for _, u := range users {
		var baseDir string
		if dir != "" {
			baseDir = dir
		} else if u == "root" {
			baseDir = "/root"
		} else {
			baseDir = filepath.Join("/home", u)
		}
		console.PrintInfo(fmt.Sprintf("Publishing for user %s from %s", u, baseDir))
		localFiles := collectLocalPatterns(baseDir, include)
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
		var upload []storage.FileData
		for _, f := range gatherUploadPatterns(baseDir, include) {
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
		_ = json.NewEncoder(&buf).Encode(payload)
		url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?upload=1", b, h, u)
		if globals.DryRun || *legacyDry {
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
		_ = json.NewDecoder(resp.Body).Decode(&out)
		pretty(out)
	}
}
