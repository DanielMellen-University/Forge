package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"unicode"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
)

// runGraph reads the build description without creating a runner.
func runGraph(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("graph", flag.ContinueOnError)
	file := fileFlag(fs)
	profile := profileFlag(fs)
	format := fs.String("format", "text", "output format: text, dot, or mermaid")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "Usage: forge graph [-f buildfile] [--profile name] [--format text|dot|mermaid] [task]")
		fs.PrintDefaults()
	}
	rest, done, code := parseFlagsAnywhere(fs, args, stderr, "format", "profile")
	if done {
		return code
	}
	if len(rest) > 1 {
		fmt.Fprintf(stderr, "forge graph: expected at most one task, got %d\n", len(rest))
		return ExitUsage
	}
	if *format != "text" && *format != "dot" && *format != "mermaid" {
		fmt.Fprintln(stderr, "forge graph: --format must be text, dot, or mermaid")
		return ExitUsage
	}
	description, err := buildfile.Read(*file)
	if err != nil {
		printGraphReadError(stderr, *file, err)
		return ExitError
	}
	description, code = profile.apply("graph", description, stderr)
	if code != ExitOK {
		return code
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
		fmt.Fprintf(stderr, "%s: %v\n", graphPath(*file), err)
		return ExitError
	}
	var output string
	switch *format {
	case "dot":
		output = drawing.DOT()
	case "mermaid":
		output = drawing.Mermaid()
	default:
		output = drawing.Text()
	}
	n, err := io.WriteString(stdout, output)
	if err == nil && n != len(output) {
		err = io.ErrShortWrite
	}
	if err != nil {
		fmt.Fprintf(stderr, "forge graph: cannot write output: %v\n", err)
		return ExitError
	}
	return ExitOK
}

// Graph output is routinely captured as a shareable artifact. Parse errors
// can contain arbitrary input tokens, so preserve location but omit tokens.
func printGraphReadError(w io.Writer, path string, err error) {
	var located *buildfile.Error
	var invalid buildfile.Errors
	var fileErr *os.PathError
	switch {
	case errors.As(err, &located):
		fmt.Fprintf(w, "%s:%d:%d: invalid build file syntax; run forge check for details\n",
			graphPath(located.Pos.File), located.Pos.Line, located.Pos.Col)
	case errors.As(err, &invalid) && len(invalid) > 0:
		p := invalid[0].Pos
		fmt.Fprintf(w, "%s:%d:%d: invalid build file; run forge check for details\n",
			graphPath(p.File), p.Line, p.Col)
	case errors.As(err, &fileErr):
		fmt.Fprintf(w, "%s: cannot read build file: %v\n", graphPath(path), fileErr.Err)
	default:
		fmt.Fprintf(w, "%s: cannot read build file\n", graphPath(path))
	}
}

func graphPath(path string) string {
	for _, r := range path {
		if !unicode.IsGraphic(r) {
			return strconv.QuoteToGraphic(path)
		}
	}
	return path
}
