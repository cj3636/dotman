package main

import (
	"fmt"
	"os"
)

func usage() {
	fmt.Println("DotMan: dotfile manager and server")
	fmt.Println("Usage: dotman <command> [options]")
	fmt.Println("Commands:")
	fmt.Println(" serve Start the DotMan server")
	fmt.Println(" list List hosts/users/files")
	fmt.Println(" compare Compare local files to server")
	fmt.Println(" upload Upload files to server")
	fmt.Println(" publish Smart upload (only changed/missing)")
	fmt.Println(" install Smart download (install dotfiles)")
	fmt.Println(" download Download all files for a user")
	fmt.Println(" backup Trigger server backup")
	fmt.Println(" restore Restore server backup")
	fmt.Println(" delete Delete file or purge host")
	fmt.Println(" purge-all Purge all server data (danger!)")
	fmt.Println(" local-backup Create local tar(.gz) backup")
	fmt.Println(" local-restore Restore from local backup")
	fmt.Println(" login Store server credentials")
	fmt.Println(" logout Remove stored credentials")
	fmt.Println(" auth-info Show stored credentials")
	fmt.Println(" help Show command-specific help")
	fmt.Println(" init Generate encrypted configs (.yaml) and server.env")
	fmt.Println(" status Query server status")
	fmt.Println(" (any command) -h or --help for details")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(0)
	}
	cmd := os.Args[1]
	args := os.Args[2:]

	// dotman help <command>
	if cmd == "help" && len(args) > 0 {
		showHelp(args[0])
		return
	}
	// dotman <command> ... --help/-h/help anywhere in args
	for _, a := range args {
		if a == "-h" || a == "--help" || a == "help" {
			showHelp(cmd)
			return
		}
	}

	switch cmd {
	case "serve":
		serveCmd(args)
	case "list":
		listCmd(args)
	case "compare":
		compareCmd(args)
	case "upload":
		uploadCmd(args)
	case "publish":
		publishCmd(args)
	case "install":
		installCmd(args)
	case "download":
		downloadCmd(args)
	case "backup":
		backupCmd(args)
	case "restore":
		restoreCmd(args)
	case "delete":
		deleteCmd(args)
	case "purge-all":
		purgeAllCmd(args)
	case "local-backup":
		localBackupCmd(args)
	case "local-restore":
		localRestoreCmd(args)
	case "login":
		loginCmd(args)
	case "logout":
		logoutCmd(args)
	case "auth-info":
		authInfoCmd()
	case "status":
		statusCmd(args)
	case "init":
		initCmd(args)
	default:
		fmt.Printf("Unknown command: %s\n\n", cmd)
		usage()
		os.Exit(1)
	}
}
