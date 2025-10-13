package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strings"

	"DotMan/internal/console"
)

func backupCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("backup", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) host")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("backup")
		return
	}
	_ = fs.Parse(args)
	pos := fs.Args()
	var host string
	if len(pos) > 0 {
		host = pos[0]
	}
	if host == "" {
		host = *legacyHost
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
	if host == "" {
		console.PrintFail("usage: backup HOST")
		return
	}
	pretty(postEmpty(fmt.Sprintf("%s/api/hosts/%s?backup=1", b, host), t))
}

func restoreCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("restore", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) host")
	legacyName := fs.String("name", "", "(deprecated) backup name")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("restore")
		return
	}
	_ = fs.Parse(args)
	pos := fs.Args()
	var host, name string
	if len(pos) > 0 {
		host = pos[0]
	}
	if len(pos) > 1 {
		name = pos[1]
	}
	if host == "" {
		host = *legacyHost
	}
	if name == "" {
		name = *legacyName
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
	if host == "" || name == "" {
		console.PrintFail("usage: restore HOST NAME")
		return
	}
	payload := map[string]string{"name": name}
	var buf strings.Builder
	_ = json.NewEncoder(&buf).Encode(payload)
	url := fmt.Sprintf("%s/api/hosts/%s/restore", b, host)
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
