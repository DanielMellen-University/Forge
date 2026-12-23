package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
)

// runGraph reads the build description without creating a runner.
func runGraph(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("graph", flag.ContinueOnError)
	file := fileFlag(fs)
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: forge graph [-f buildfile] [task]")
		fs.PrintDefaults()
	}
	rest, done, code := parseFlagsAnywhere(fs, args, stderr)
	if done {
		return code
	}
	if len(rest) > 1 {
		fmt.Fprintf(stderr, "forge graph: expected at most one task, got %d\n", len(rest))
		return ExitUsage
	}
	description, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	g := graph.Build(description)
	var drawing graph.Drawing
	if len(rest) == 1 {
		drawing, err = g.DrawFor(rest[0])
	} else {
		drawing, err = g.Draw()
	}
	if err != nil {
		var unknown *graph.UnknownDrawingTarget
		if errors.As(err, &unknown) {
			fmt.Fprintf(stderr, "forge graph: %v\n", unknown)
			return ExitUsage
		}
		fmt.Fprintf(stderr, "%s: %v\n", *file, err)
		return ExitError
	}
	fmt.Fprint(stdout, drawing.Text())
	return ExitOK
}
