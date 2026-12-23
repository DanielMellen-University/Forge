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
	profile := profileFlag(fs)
	rest, done, code := parseFlagsAnywhere(fs, args, stderr, "profile")
	if done {
		return code
	}
	if len(rest) > 1 {
		fmt.Fprintf(stderr, "forge order: expected at most one task, got %d\n", len(rest))
		return ExitUsage
	}
	f, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	f, code = profile.apply("order", f, stderr)
	if code != ExitOK {
		return code
	}
	g := graph.Build(f)
	var order []string
	if len(rest) == 1 || f.Default != nil {
		target, code := chooseTarget(f, rest, stderr)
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
