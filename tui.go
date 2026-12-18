package main

import (
	"fmt"
	"os"
	"strings"
)

const tokenEnvVar = "CODEX_TETHER_TOKEN"

// runTUI starts the Codex TUI. With a live shared server it attaches with
// --remote, using the app's own CLI so client and server versions match;
// otherwise it runs that CLI locally.
func runTUI(stateDir string, args []string) int {
	if !isTUI(args) {
		real, err := realCLI(stateDir, "")
		if err != nil {
			fmt.Fprintln(os.Stderr, "codex-tether:", err)
			return 1
		}
		return passthrough(real, args, os.Environ())
	}
	ep, token, err := liveEndpoint(stateDir)
	if err != nil || os.Getenv(disableVar) == "1" {
		real, rerr := realCLI(stateDir, "")
		if rerr != nil {
			fmt.Fprintln(os.Stderr, "codex-tether:", rerr)
			return 1
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "codex-tether: %v; running locally\n", err)
		}
		return passthrough(real, args, os.Environ())
	}
	fmt.Fprintf(os.Stderr, "codex-tether: attached to the desktop app server (%s)\n", ep.URL)
	env := append(os.Environ(), tokenEnvVar+"="+token)
	return passthrough(ep.RealCLI, withRemote(args, ep.URL), env)
}

// tuiSubcommands open the interactive TUI and accept --remote.
var tuiSubcommands = map[string]bool{"resume": true, "fork": true, "agents": true}

// nonTUISubcommands run without the TUI (exec, login, mcp, ...) and reject
// --remote. Any other first positional argument is a prompt for a new TUI
// session.
var nonTUISubcommands = map[string]bool{
	"exec": true, "e": true, "review": true, "login": true, "logout": true,
	"mcp": true, "plugin": true, "app-server": true, "remote-control": true,
	"app": true, "completion": true, "update": true, "doctor": true,
	"sandbox": true, "debug": true, "queue": true, "archive": true,
	"delete": true, "unarchive": true, "migrate-rollouts": true,
	"migrate-nfs-db": true, "exec-server": true, "features": true,
	"help": true, "mcp-server": true, "apply": true, "a": true, "cloud": true,
}

// isTUI reports whether `codex args` starts the interactive TUI, so that
// `codex-tether tui` can stand in for every `codex` call: TUI sessions attach
// to the shared server, everything else runs the real CLI unchanged.
func isTUI(args []string) bool {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			return true
		case infoFlags[a]:
			return false
		case valueFlags[a] || a == "-i" || a == "--image":
			i++
		case !strings.HasPrefix(a, "-"):
			if tuiSubcommands[a] {
				return true
			}
			return !nonTUISubcommands[a]
		}
	}
	return true
}

// withRemote adds the --remote flags ahead of a `--` separator, if any, so
// they stay options rather than becoming part of a prompt.
func withRemote(args []string, url string) []string {
	remote := []string{"--remote", url, "--remote-auth-token-env", tokenEnvVar}
	for i, a := range args {
		if a == "--" {
			out := append(append(append([]string{}, args[:i]...), remote...), args[i:]...)
			return out
		}
	}
	return append(append([]string{}, args...), remote...)
}
