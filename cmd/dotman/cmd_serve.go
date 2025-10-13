package main

import (
	"flag"
	"fmt"
	"os"

	"DotMan/internal/config"
	"DotMan/internal/server"
)

func serveCmd(args []string) {
	// positional-first: serve [config_path]
	args = parseGlobalFlags(args)
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	legacyConfig := fs.String("config", "", "(deprecated) server config path")
	_ = fs.Parse(args)
	pos := fs.Args()
	var cfgPath string
	if len(pos) > 0 {
		cfgPath = pos[0]
	} else {
		cfgPath = *legacyConfig
	}
	cfg, err := config.LoadServer(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}
	api := server.New(cfg)
	if err := api.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
		os.Exit(1)
	}
}

func initCmd(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	target := fs.String("target", "all", "server|client|all")
	_ = fs.Parse(args)
	switch *target {
	case "server":
		sp, env, err := config.InitServer()
		if err != nil {
			fmt.Println("init server error:", err)
			return
		}
		fmt.Println("server.yaml (encrypted):", sp)
		fmt.Println("server.env:", env)
	case "client":
		cp, err := config.InitClient()
		if err != nil {
			fmt.Println("init client error:", err)
			return
		}
		fmt.Println("client.yaml (encrypted):", cp)
	case "all":
		sp, env, err := config.InitServer()
		if err != nil {
			fmt.Println("init server error:", err)
		}
		cp, err := config.InitClient()
		if err != nil {
			fmt.Println("init client error:", err)
		}
		fmt.Println("server.yaml (encrypted):", sp)
		fmt.Println("server.env:", env)
		fmt.Println("client.yaml (encrypted):", cp)
	default:
		fmt.Println("invalid target; use server|client|all")
	}
}
