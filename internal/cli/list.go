package cli

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func runList(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	file := fileFlag(fs)
	if done, code := parseFlags(fs, args, stderr); done {
		return code
	}
	f, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	for _, t := range f.Tasks {
		printTask(stdout, f, t)
	}
	return ExitOK
}

func printTask(w io.Writer, f *buildfile.File, t *buildfile.Task) {
	name := t.Name
	if f.Default != nil && f.Default.Text == t.Name {
		name += " (default)"
	}
	fmt.Fprintln(w, name)
	printList(w, "deps", t.Deps)
	printList(w, "inputs", t.Inputs)
	printList(w, "outputs", t.Outputs)
	for _, c := range t.Commands {
		args := make([]string, len(c.Args))
		for i, a := range c.Args {
			args[i] = quoteArg(a.Text)
		}
		fmt.Fprintf(w, "  command: %s\n", strings.Join(args, " "))
	}
}

func printList(w io.Writer, key string, vs []buildfile.Value) {
	if len(vs) == 0 {
		return
	}
	items := make([]string, len(vs))
	for i, v := range vs {
		items[i] = v.Text
	}
	fmt.Fprintf(w, "  %s: %s\n", key, strings.Join(items, ", "))
}

// quoteArg shows an argument the way it would be written in a build
// file when it is empty or contains spaces.
func quoteArg(s string) string {
	if s == "" || strings.ContainsAny(s, " \t\"") {
		return "\"" + strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(s) + "\""
	}
	return s
}
