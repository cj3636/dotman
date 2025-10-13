package main

import (
	"flag"

	"DotMan/internal/console"
)

func statusCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	legacyBase := fs.String("base", "", "(deprecated) base")
	legacyToken := fs.String("token", "", "(deprecated) token")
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
	res := getJSON(b+"/api/status", t)
	pretty(res)
	console.PrintOK("status OK")

}
