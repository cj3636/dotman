package main

import (
	"os"
)

// Global options parsed from anywhere in the invocation (minimal parser).
type globalOpts struct {
	Base    string
	Token   string
	User    string
	DryRun  bool
	Verbose bool
	NoColor bool
	Config  string // client config path (optional; future)
}

// package-level current globals to be read by handlers
var globals globalOpts

// parseGlobalFlags scans args for known global flags and returns cleaned args.
// Supported forms: --flag value, --flag=value, boolean flags as --flag.
func parseGlobalFlags(argv []string) (clean []string) {
	clean = make([]string, 0, len(argv))
	i := 0
	for i < len(argv) {
		a := argv[i]
		if len(a) >= 2 && a[0:2] == "--" {
			// handle key=value
			if eq := indexRune(a, '='); eq > 2 {
				key := a[2:eq]
				val := a[eq+1:]
				setGlobal(key, val)
				i++
				continue
			}
			key := a[2:]
			// boolean flags
			switch key {
			case "dry-run":
				globals.DryRun = true
				i++
				continue
			case "verbose":
				globals.Verbose = true
				i++
				continue
			case "no-color":
				globals.NoColor = true
				i++
				continue
			}
			// flags with a value (next token)
			if i+1 < len(argv) {
				val := argv[i+1]
				setGlobal(key, val)
				i += 2
				continue
			}
			// missing value: treat as clean to let command error later
			clean = append(clean, a)
			i++
			continue
		}
		clean = append(clean, a)
		i++
	}
	return clean
}

func setGlobal(key, val string) {
	switch key {
	case "base":
		globals.Base = val
	case "token":
		globals.Token = val
	case "user":
		globals.User = val
	case "config":
		globals.Config = val
	}
}

// indexRune returns index of first '=' in s or -1.
func indexRune(s string, r byte) int {
	for i := 0; i < len(s); i++ {
		if s[i] == r {
			return i
		}
	}
	return -1
}

// envDefault returns environment variable value or empty string.
func envDefault(k string) string { return os.Getenv(k) }
