package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strings"

	"DotMan/internal/console"
)

func uploadCmd(args []string) {
	args = parseGlobalFlags(args)
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("upload")
		return
	}
	fs := flag.NewFlagSet("upload", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) hostname")
	legacyUser := fs.String("user", "", "(deprecated) username")
	legacyDir := fs.String("dir", "", "(deprecated) local directory")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	legacyDry := fs.Bool("dry-run", false, "dry run")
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
	dryRun := globals.DryRun || *legacyDry
	if host == "" || user == "" || dir == "" {
		console.PrintFail("usage: upload DIR HOST USER [--dry-run]")
		return
	}
	files := gatherUpload(dir)
	if len(files) == 0 {
		console.PrintWarn("no files found in directory: " + dir)
		return
	}
	payload := map[string]any{"files": files}
	var buf strings.Builder
	_ = json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?upload=1", b, host, user)
	if dryRun {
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
	_ = json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}
