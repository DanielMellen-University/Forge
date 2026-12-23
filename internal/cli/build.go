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
	jobs := fs.Int("j", 0, "most tasks to run at once, 0 for automatic")
	fs.IntVar(jobs, "jobs", 0, "most tasks to run at once, 0 for automatic")
	settings := settingsFlag(fs)
	profile := profileFlag(fs)
	noCache := fs.Bool("no-cache", false, "do not read or write the output cache")
	report := fs.String("report", "text", "build report format: text, json, or none")
	rest, done, code := parseFlagsAnywhere(fs, args, stderr, "j", "jobs", "report", "profile")
	if done {
		return code
	}
	if *report != "text" && *report != "json" && *report != "none" {
		fmt.Fprintf(stderr, "forge build: --report must be text, json, or none, got %q\n", *report)
		return ExitUsage
	}
	if *jobs < 0 {
		fmt.Fprintf(stderr, "forge build: -j must be 0 or more, got %d\n", *jobs)
		return ExitUsage
	}
	if len(rest) > 1 {
		fmt.Fprintf(stderr, "forge build: expected at most one task, got %d\n", len(rest))
		return ExitUsage
	}
	f, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	f, code = profile.apply("build", f, stderr)
	if code != ExitOK {
		return code
	}
	target, code := chooseTarget(f, rest, stderr)
	if code != ExitOK {
		return code
	}
	dir, err := runner.Dir(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	r := &runner.Runner{Dir: dir, Stdout: stdout, Stderr: stderr, Jobs: *jobs, NoCache: *noCache, Settings: *settings}
	if _, err := r.Build(f, target); err != nil {
		printReport(*report, r.LastReport(), stdout, stderr)
		var c *graph.CycleError
		if errors.As(err, &c) {
			fmt.Fprintf(stderr, "%s: %v\n", *file, err)
		} else {
			fmt.Fprintln(stderr, err)
		}
		return ExitError
	}
	printReport(*report, r.LastReport(), stdout, stderr)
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

// printReport prints the build report in the chosen format. Text
// goes to standard error with the other progress lines, so standard
// output stays reserved for command output. JSON goes to standard
// output, where scripts can read it; command output still goes
// there too, so a script that needs clean JSON should keep task
// commands quiet. None prints no report.
func printReport(format string, rep *runner.Report, stdout, stderr io.Writer) {
	if rep == nil {
		return
	}
	switch format {
	case "text":
		fmt.Fprint(stderr, rep.Text())
	case "json":
		data, err := rep.JSON()
		if err != nil {
			fmt.Fprintf(stderr, "forge: cannot render build report: %v\n", err)
			return
		}
		fmt.Fprintln(stdout, string(data))
	case "none":
	}
}
