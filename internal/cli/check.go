package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func runCheck(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	file := fileFlag(fs)
	if done, code := parseFlags(fs, args, stderr); done {
		return code
	}
	f, err := buildfile.Read(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	noun := "tasks"
	if len(f.Tasks) == 1 {
		noun = "task"
	}
	fmt.Fprintf(stdout, "%s: ok, %d %s\n", *file, len(f.Tasks), noun)
	return ExitOK
}
