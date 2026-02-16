package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"upman/cmd"
)

var version = "dev"

func main() {
	flag.Usage = usage

	configPath := flag.String("config", "config.yaml", "path to config file")
	configPathShort := flag.String("c", "config.yaml", "path to config file (short)")
	verbose := flag.Bool("verbose", false, "enable verbose logging")
	verboseShort := flag.Bool("v", false, "enable verbose logging (short)")
	flag.Parse()

	if *configPathShort != "config.yaml" {
		*configPath = *configPathShort
	}
	if *verboseShort {
		*verbose = true
	}

	logLevel := slog.LevelInfo
	if *verbose {
		logLevel = slog.LevelDebug
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))

	args := flag.Args()
	if len(args) == 0 {
		args = []string{"run"}
	}

	var err error
	switch args[0] {
	case "run":
		err = cmd.Run(*configPath, logger, version)
	case "validate":
		err = cmd.Validate(*configPath, logger)
	case "status":
		err = cmd.Status(*configPath, logger)
	case "check":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Error: check command requires check name")
			fmt.Fprintln(os.Stderr, "Usage: upman check <check-name>")
			os.Exit(1)
		}
		err = cmd.Check(*configPath, args[1], logger)
	case "version":
		fmt.Printf("upman version %s\n", version)
		return
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown command '%s'\n", args[0])
		usage()
		os.Exit(1)
	}

	if err != nil {
		logger.Error("command failed", "error", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintf(os.Stderr, `upman - Dead Simple Uptime Monitor

Usage:
  upman [command] [flags]

Commands:
  run          Run the monitor (default)
  validate     Validate configuration file
  status       Print current status
  check        Run a single check immediately
  version      Print version

Flags:
  --config, -c    Path to config file (default: config.yaml)
  --verbose, -v   Enable verbose logging

Examples:
  upman
  upman run --config /etc/upman/config.yaml
  upman validate
  upman status
  upman check my-website
  upman version
`)
}
