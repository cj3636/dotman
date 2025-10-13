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

func downloadCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("download", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) hostname")
	legacyUser := fs.String("user", "", "(deprecated) username")
	legacyDir := fs.String("dir", "", "(deprecated) local dir to save")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("download")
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
	if dir == "" {
		dir = *legacyDir
	}
	if host == "" {
		host = *legacyHost
	}
	if user == "" {
		user = *legacyUser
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
	if host == "" || user == "" || dir == "" {
		console.PrintFail("usage: download DIR HOST USER")
		return
	}
	meta := getJSON(fmt.Sprintf("%s/api/hosts/%s/users/%s", b, host, user), t)
	m := meta.(map[string]any)
	arr, _ := m["files"].([]any)
	if len(arr) == 0 {
		console.PrintWarn("no files found for user: " + user)
		return
	}
	for _, it := range arr {
		obj := it.(map[string]any)
		path := obj["path"].(string)
		url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files/%s", b, host, user, path)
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
		localPath := filepath.Join(dir, path)
		_ = os.MkdirAll(filepath.Dir(localPath), 0o755)
		_ = os.WriteFile(localPath, bts, 0o600)
		console.PrintOK("downloaded " + path)
	}
}
