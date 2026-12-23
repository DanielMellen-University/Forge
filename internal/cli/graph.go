package cli

import (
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
		fmt.Fprintln(stderr, "Usage: forge graph [-f buildfile]")
		fs.PrintDefaults()
	}
	if done, code := parseFlags(fs, args, stderr); done {
		return code
	}
	description, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	drawing, err := graph.Build(description).Draw()
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", *file, err)
		return ExitError
	}
	fmt.Fprint(stdout, drawing.Text())
	return ExitOK
}
