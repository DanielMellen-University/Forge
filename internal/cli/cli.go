// Package cli implements the forge command line.
package cli

import (
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/version"
)

// Exit codes returned by Run.
const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

const usage = `forge is a small build system.

Usage:
  forge <command> [arguments]

Commands:
  help       Show this help
  build      Build a task and the tasks it depends on
  check      Check the build file for errors
  list       List the tasks in the build file
  order      Show the order tasks would run in
  graph      Draw task dependencies without running tasks
  cache      Show or clear the output cache
  watch      Rebuild when inputs change
  version    Show the forge version
`

// Version is the forge version string.
const Version = version.Current

// Run executes one command and returns the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return ExitUsage
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return ExitOK
	case "watch":
		return runWatch(args[1:], stdout, stderr)
	case "build":
		return runBuild(args[1:], stdout, stderr)
	case "check":
		return runCheck(args[1:], stdout, stderr)
	case "cache":
		return runCache(args[1:], stdout, stderr)
	case "graph":
		return runGraph(args[1:], stdout, stderr)
	case "order":
		return runOrder(args[1:], stdout, stderr)
	case "list":
		return runList(args[1:], stdout, stderr)
	case "version", "--version":
		fmt.Fprintln(stdout, "forge "+Version)
		return ExitOK
	default:
		fmt.Fprintf(stderr, "forge: unknown command %q\n", args[0])
		fmt.Fprint(stderr, usage)
		return ExitUsage
	}
}
