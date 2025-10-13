package main

import (
	"fmt"

	"DotMan/internal/console"
)

func listCmd(args []string) {
	args = parseGlobalFlags(args)
	pos := args
	host := ""
	user := ""
	if len(pos) > 0 {
		host = pos[0]
	}
	if len(pos) > 1 {
		user = pos[1]
	}
	baseIn := globals.Base
	tokenIn := globals.Token
	b, t := resolveBaseToken(baseIn, tokenIn)
	if host == "" {
		pretty(getJSON(b+"/api/hosts", t))
		return
	}
	if user == "" {
		pretty(getJSON(fmt.Sprintf("%s/api/hosts/%s/users", b, host), t))
		return
	}
	pretty(getJSON(fmt.Sprintf("%s/api/hosts/%s/users/%s", b, host, user), t))
	console.PrintOK("list complete")
}
