package main

import (
	"fmt"
	"strings"

	"DotMan/internal/console"
)

// login <url> [token]
func loginCmd(args []string) {
	args = parseGlobalFlags(args)
	var b, tok string
	if len(args) > 0 {
		b = strings.TrimSpace(args[0])
	}
	if len(args) > 1 {
		tok = strings.TrimSpace(args[1])
	}
	if b == "" {
		console.PrintFail("usage: login <url> [token]")
		return
	}
	if tok == "" {
		fmt.Print("Enter token (leave empty for none): ")
		var inp string
		_, _ = fmt.Scanln(&inp)
		tok = strings.TrimSpace(inp)
	}
	if err := saveAuth(b, tok); err != nil {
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
	b, tok, err := loadAuth()
	if err != nil {
		console.PrintWarn(fmt.Sprintf("no stored credentials (%v)", err))
		return
	}
	mask := tok
	if len(mask) > 6 {
		mask = mask[:3] + "..." + mask[len(mask)-3:]
	}
	pretty(map[string]any{"base": b, "token": mask})
}
