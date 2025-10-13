package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"DotMan/internal/console"
)

func compareCmd(args []string) {
	args = parseGlobalFlags(args)
	pos := args
	var path, user, host string
	if len(pos) > 0 {
		path = pos[0]
	}
	if len(pos) > 1 {
		user = pos[1]
	}
	if len(pos) > 2 {
		host = pos[2]
	}
	b, t := resolveBaseToken(globals.Base, globals.Token)
	if host == "" || user == "" || path == "" {
		console.PrintFail("usage: compare <path> [user] [host]")
		return
	}
	clientFiles := collectLocal(path)
	payload := map[string]any{"files": clientFiles}
	var buf strings.Builder
	_ = json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/users/%s/files?compare=1", b, host, user)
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
