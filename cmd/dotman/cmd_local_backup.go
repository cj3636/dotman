package main

import (
	"flag"
	"os"
	"path/filepath"
	"time"

	"DotMan/internal/console"
)

func localBackupCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("local-backup", flag.ContinueOnError)
	legacyDir := fs.String("dir", "", "(deprecated) directory to backup")
	legacyOut := fs.String("out", "", "(deprecated) output directory")
	legacyName := fs.String("name", "", "(deprecated) name")
	noCompress := fs.Bool("no-compress", false, "disable gzip compression")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("local-backup")
		return
	}
	_ = fs.Parse(args)
	pos := fs.Args()
	var dir, outDir, name string
	if len(pos) > 0 {
		dir = pos[0]
	}
	if len(pos) > 1 {
		outDir = pos[1]
	}
	if len(pos) > 2 {
		name = pos[2]
	}
	if dir == "" {
		dir = *legacyDir
	}
	if outDir == "" {
		outDir = *legacyOut
	}
	if name == "" {
		name = *legacyName
	}
	if dir == "" {
		console.PrintFail("usage: local-backup DIR [OUT] [NAME]")
		return
	}
	if outDir == "" {
		outDir = "dotman-local-backups"
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		console.PrintFail(err.Error())
		return
	}
	stamp := time.Now().Format("20060102-150405")
	fname := name
	if fname == "" {
		fname = stamp
	}
	if *noCompress {
		fname += ".tar"
	} else {
		fname += ".tar.gz"
	}
	fpath := filepath.Join(outDir, fname)
	if err := makeTar(dir, fpath, !*noCompress); err != nil {
		console.PrintFail(err.Error())
		return
	}
	console.PrintOK("local backup created: " + fpath)
}

func localRestoreCmd(args []string) {
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("local-restore", flag.ContinueOnError)
	legacyFile := fs.String("file", "", "(deprecated) backup file")
	legacyDir := fs.String("dir", "", "(deprecated) target directory")
	backupExisting := fs.Bool("backup-existing", true, "backup existing dir before restore")
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		showHelp("local-restore")
		return
	}
	_ = fs.Parse(args)
	pos := fs.Args()
	var file, target string
	if len(pos) > 0 {
		file = pos[0]
	}
	if len(pos) > 1 {
		target = pos[1]
	}
	if file == "" {
		file = *legacyFile
	}
	if target == "" {
		target = *legacyDir
	}
	if file == "" || target == "" {
		console.PrintFail("usage: local-restore FILE DIR")
		return
	}
	if *backupExisting {
		if _, err := os.Stat(target); err == nil {
			_ = os.MkdirAll("dotman-local-pre", 0o755)
			pre := filepath.Join("dotman-local-pre", filepath.Base(target)+"-"+time.Now().Format("20060102-150405")+".tar.gz")
			_ = makeTar(target, pre, true)
			console.PrintInfo("existing directory backed up to " + pre)
		}
	}
	if err := extractTar(file, target); err != nil {
		console.PrintFail(err.Error())
		return
	}
	console.PrintOK("local restore complete")
}
