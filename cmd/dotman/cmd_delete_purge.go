package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"strings"

	"DotMan/internal/console"
)

func deleteCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("delete", flag.ContinueOnError)
	legacyHost := fs.String("host", "", "(deprecated) host")
	legacyRel := fs.String("rel", "", "(deprecated) relative path")
	legacyPurge := fs.Bool("purge", false, "purge entire host")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	legacyDry := fs.Bool("dry-run", false, "dry run")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("delete")
		return
	}
	_ = fs.Parse(args)
	pos := fs.Args()
	var host, rel string
	if len(pos) > 0 {
		host = pos[0]
	}
	if len(pos) > 1 {
		rel = pos[1]
	}
	if host == "" {
		host = *legacyHost
	}
	if rel == "" {
		rel = *legacyRel
	}
	purge := *legacyPurge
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
	if host == "" {
		console.PrintFail("usage: delete HOST [REL] [--purge]")
		return
	}
	var url string
	if purge {
		url = fmt.Sprintf("%s/api/hosts/%s?confirm=yes", b, host)
	} else if rel != "" {
		url = fmt.Sprintf("%s/api/hosts/%s/delete/%s?confirm=yes", b, host, rel)
	} else {
		console.PrintFail("need -rel or --purge")
		return
	}
	if dryRun {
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
	_ = json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}

func purgeAllCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("purge-all", flag.ContinueOnError)
	legacyConfirm := fs.Bool("confirm", false, "confirm purge all data")
	legacyBase := fs.String("base", "", "(deprecated) base url")
	legacyToken := fs.String("token", "", "(deprecated) token")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("purge-all")
		return
	}
	_ = fs.Parse(args)
	baseIn := globals.Base
	if baseIn == "" {
		baseIn = *legacyBase
	}
	tokenIn := globals.Token
	if tokenIn == "" {
		tokenIn = *legacyToken
	}
	b, t := resolveBaseToken(baseIn, tokenIn)
	if !*legacyConfirm {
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
	_ = json.NewDecoder(resp.Body).Decode(&out)
	pretty(out)
}
