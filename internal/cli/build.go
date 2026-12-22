package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
	runner "github.com/DanielMellen-University/Forge/internal/run"
)

func runBuild(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	file := fileFlag(fs)
	fs.SetOutput(io.Discard)
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fs.SetOutput(stderr)
			fs.Usage()
			return ExitOK
		}
		fmt.Fprintf(stderr, "forge build: %v\n", err)
		return ExitUsage
	}
	if fs.NArg() > 1 {
		fmt.Fprintf(stderr, "forge build: expected at most one task, got %d\n", fs.NArg())
		return ExitUsage
	}
	f, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	target, code := chooseTarget(f, fs.Args(), stderr)
	if code != ExitOK {
		return code
	}
	dir, err := runner.Dir(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	r := &runner.Runner{Dir: dir, Stdout: stdout, Stderr: stderr}
	if _, err := r.Build(f, target); err != nil {
		var c *graph.CycleError
		if errors.As(err, &c) {
			fmt.Fprintf(stderr, "%s: %v\n", *file, err)
		} else {
			fmt.Fprintln(stderr, err)
		}
		return ExitError
	}
	fmt.Fprintf(stderr, "forge: %s done\n", target)
	return ExitOK
}

// chooseTarget picks the task to build: the one named on the command
// line, otherwise the default task.
func chooseTarget(f *buildfile.File, args []string, stderr io.Writer) (string, int) {
	if len(args) == 1 {
		if f.Task(args[0]) == nil {
			fmt.Fprintf(stderr, "forge build: unknown task %q\n", args[0])
			return "", ExitUsage
		}
		return args[0], ExitOK
	}
	if f.Default != nil {
		return f.Default.Text, ExitOK
	}
	fmt.Fprintln(stderr, "forge build: no task given and the build file sets no default")
	return "", ExitUsage
}
