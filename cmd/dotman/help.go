package main

import "fmt"

func showHelp(cmd string) {
	switch cmd {
	case "list":
		fmt.Println(`Usage: dotman list [HOST] [USER] [--base URL] [--token TOKEN] Lists hosts, users, or files depending on provided positionals. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "compare":
		fmt.Println(`Usage: dotman compare <path> <user> <host> [--base URL] [--token TOKEN] Compares local dotfiles with those on a remote host. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "upload":
		fmt.Println(`Usage: dotman upload DIR HOST USER [--dry-run] [--base URL] [--token TOKEN] Uploads files from DIR to HOST/USER on the server. Global flags: --base URL Override server base URL --token TOKEN Override token --dry-run Simulate upload without making changes`)
	case "publish":
		fmt.Println(`Usage: dotman publish DIR HOST USER [--dry-run] [--base URL] [--token TOKEN] Compares and uploads missing/changed files from DIR to HOST/USER. Global flags: --base URL Override server base URL --token TOKEN Override token --dry-run Simulate publish without making changes`)
	case "install":
		fmt.Println(`Usage: dotman install DIR HOST USER [--dry-run] [--base URL] [--token TOKEN] Downloads files for HOST/USER to DIR. Global flags: --base URL Override server base URL --token TOKEN Override token --dry-run Simulate install without making changes`)
	case "download":
		fmt.Println(`Usage: dotman download DIR HOST USER [--base URL] [--token TOKEN] Downloads files for HOST/USER to DIR. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "backup":
		fmt.Println(`Usage: dotman backup HOST [--base URL] [--token TOKEN] Triggers a backup for HOST. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "restore":
		fmt.Println(`Usage: dotman restore HOST NAME [--base URL] [--token TOKEN] Restores backup NAME for HOST. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "delete":
		fmt.Println(`Usage: dotman delete HOST [REL] [--purge] [--dry-run] [--base URL] [--token TOKEN] Deletes a file (REL) or purges a host. Requires HOST and either REL or --purge. Global flags: --base URL Override server base URL --token TOKEN Override token --dry-run Simulate delete without making changes`)
	case "purge-all":
		fmt.Println(`Usage: dotman purge-all -confirm [--base URL] [--token TOKEN] Purges all hosts. Requires -confirm flag. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "local-backup":
		fmt.Println(`Usage: dotman local-backup DIR [OUT] [NAME] Creates a local tar backup of DIR.`)
	case "local-restore":
		fmt.Println(`Usage: dotman local-restore FILE DIR Restores a local tar backup to DIR.`)
	case "login":
		fmt.Println(`Usage: dotman login <url> <token> Login to a DotMan server and save credentials to client.yaml.`)
	case "logout":
		fmt.Println(`Usage: dotman logout Logout from DotMan and remove credentials from client.yaml.`)
	case "auth-info":
		fmt.Println(`Usage: dotman auth-info Show authentication info from client.yaml.`)
	case "init":
		fmt.Println(`Usage: dotman init [--target server|client|all] Generate encrypted configs (.yaml) and server.env. Global flags: --target server|client|all (default: all)`)
	case "status":
		fmt.Println(`Usage: dotman status [--base URL] [--token TOKEN] Query server status. Global flags: --base URL Override server base URL --token TOKEN Override token`)
	case "serve":
		fmt.Println(`Usage: dotman serve [CONFIG_PATH] Starts the DotMan server. Global flags: --config Path to server.yaml config file`)
	default:
		fmt.Println("Unknown command. Use 'dotman help' for a list of commands.")
	}
}
