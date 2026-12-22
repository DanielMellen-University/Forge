package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
)

// runOrder prints the order in which build would run tasks, without
// running anything.
func runOrder(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("order", flag.ContinueOnError)
	file := fileFlag(fs)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.SetOutput(stderr)
			fs.Usage()
			return ExitOK
		}
		fmt.Fprintf(stderr, "forge order: %v\n", err)
		return ExitUsage
	}
	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "forge order: expected at most one task, got %d\n", fs.NArg())
		return ExitUsage
	}
	f, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	g := graph.Build(f)
	var order []string
	if fs.NArg() == 1 || f.Default != nil {
		target, code := chooseTarget(f, fs.Args(), stderr)
		if code != ExitOK {
			return code
		}
		order, err = g.Needed(target)
	} else {
		order, err = g.Order()
	}
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", *file, err)
		return ExitError
	}
	for _, name := range order {
		fmt.Fprintln(stdout, name)
	}
	return ExitOK
}
