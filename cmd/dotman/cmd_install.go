package main

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"DotMan/internal/console"
)

func installCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) hostname")
	legacyUser := fs.String("user", "", "(deprecated) username")
	legacyDir := fs.String("dir", "", "(deprecated) local directory")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	legacyDry := fs.Bool("dry-run", false, "dry run")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("install")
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
		uhome, _ := os.UserHomeDir()
		baseu := filepath.Base(uhome)
		if baseu == "" {
			baseu = "root"
		}
		users = []string{baseu}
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
		if globals.DryRun || *legacyDry {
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
			_ = os.MkdirAll(filepath.Dir(localPath), 0o755)
			_ = os.WriteFile(localPath, bts, 0o600)
			console.PrintOK("installed " + path)
		}
	}
}
