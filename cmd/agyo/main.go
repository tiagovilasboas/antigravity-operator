package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/tiagovilasboas/antigravity-operator/internal/platform"
)

// Version is set at build time from the git tag:
//
//	go build -ldflags "-X main.Version=0.4.5" ./cmd/agyo
//
// Builds without the flag report "dev".
var Version = "dev"

// Standard CLI exit codes
const (
	ExitSuccess      = 0
	ExitRuntimeError = 1
	ExitUsageError   = 2
)

var exitFunc = os.Exit
var isTerminalFunc = func() bool {
	fi, err := os.Stdin.Stat()
	return err == nil && (fi.Mode()&os.ModeCharDevice) != 0
}

func isHelp(s string) bool {
	return s == "-h" || s == "--help" || s == "help"
}

func hasHelp(args []string) bool {
	for _, a := range args {
		if isHelp(a) {
			return true
		}
	}
	return false
}

func hasJSON(args []string) bool {
	for _, a := range args {
		if a == "--json" || a == "-json" {
			return true
		}
	}
	return false
}

// permuteArgs reorders arguments so that flags (and their values) appear before
// positional arguments. This prevents Go stdlib flag.FlagSet from stopping flag parsing
// at the first positional argument.
func permuteArgs(args []string, boolFlags map[string]bool) []string {
	var flags []string
	var positional []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			trimmed := strings.TrimLeft(arg, "-")
			if strings.Contains(trimmed, "=") {
				flags = append(flags, arg)
				continue
			}
			if trimmed == "help" || trimmed == "h" || (boolFlags != nil && boolFlags[trimmed]) {
				flags = append(flags, arg)
				continue
			}
			flags = append(flags, arg)
			if i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			positional = append(positional, arg)
		}
	}

	return append(flags, positional...)
}

func usageError(format string, a ...interface{}) {
	fmt.Fprintf(os.Stderr, "Error: "+format+"\n", a...)
	exitFunc(ExitUsageError)
}

func runtimeError(err error, hint string) {
	msg := err.Error()
	if strings.Contains(msg, "127.0.0.1:9222") || strings.Contains(msg, "connection refused") {
		fmt.Fprintf(os.Stderr, "Error: Chrome DevTools is not reachable on port 9222\n→ Start isolated Chrome with: agyo browser start\n")
		exitFunc(ExitRuntimeError)
	}
	fmt.Fprintf(os.Stderr, "Error: %s\n", msg)
	if hint != "" {
		fmt.Fprintf(os.Stderr, "→ %s\n", hint)
	}
	exitFunc(ExitRuntimeError)
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		exitFunc(ExitUsageError)
	}

	info, err := platform.Detect()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error detecting platform: %v\n", err)
		exitFunc(ExitRuntimeError)
	}

	command := os.Args[1]
	if isHelp(command) {
		printUsage()
		return
	}

	switch command {
	case "init":
		runInit(os.Args[2:])
	case "session":
		runSession(info, os.Args[2:])
	case "checkpoint":
		runCheckpoint(os.Args[2:])
	case "rollback":
		runRollback(os.Args[2:])
	case "dashboard":
		runDashboard(info, os.Args[2:])
	case "doctor":
		runDoctor(info, os.Args[2:])
	case "browser":
		runBrowser(info, os.Args[2:])
	case "computer":
		runComputer(info, os.Args[2:])
	case "notebook", "notebooklm", "nblm":
		runNotebook(info, os.Args[2:])
	case "mcp":
		runMCP(info, os.Args[2:])
	case "sync":
		runSync(info, os.Args[2:])
	case "hook":
		runHook(os.Args[2:])
	case "completion":
		runCompletion(os.Args[2:])
	case "version", "-v", "--version":
		if hasJSON(os.Args[2:]) {
			data, _ := json.MarshalIndent(map[string]string{
				"version": Version,
				"os":      info.OS,
				"arch":    info.Arch,
			}, "", "  ")
			fmt.Println(string(data))
			return
		}
		fmt.Printf("agyo (Antigravity Operator) v%s [%s/%s]\n", Version, info.OS, info.Arch)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %q\n", command)
		if suggestion := suggestCommand(command); suggestion != "" {
			fmt.Fprintf(os.Stderr, "Did you mean 'agyo %s'?\n", suggestion)
		}
		fmt.Fprintf(os.Stderr, "Run 'agyo --help' for usage.\n")
		exitFunc(ExitUsageError)
	}
}

func printUsage() {
	fmt.Println(`agyo - Antigravity Operator CLI (Autonomous Session Agent Engine)

Usage:
  agyo <command> [arguments]

Available commands:
  init        Scaffold operational memory (.agents/session/) in a project
  session     Manage session memory, status, compaction, watch, and export
  checkpoint  Create an atomic filesystem snapshot before risky changes
  rollback    Restore working tree from a saved checkpoint
  dashboard   Launch local web dashboard for live monitoring and DevTools
  doctor      Audit host readiness, tools, and session memory
  browser     Manage isolated Chrome instance and CDP automation
  notebooklm  Connect and query Google NotebookLM via browser session
  computer    Inspect desktop accessibility tree and automate GUI actions
  mcp         Serve unified stdio Model Context Protocol (MCP) server
  sync        Synchronize canonical rules, MCP configs, and embedded skills
  hook        Manage git pre-commit and Antigravity lifecycle hooks
  completion  Generate shell autocompletion script (bash, zsh, fish)
  version     Print version and system architecture

Run 'agyo <command> --help' for subcommands and flags.`)
}
