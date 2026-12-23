package cli

import (
	"flag"
	"fmt"
	"io"

	"github.com/DanielMellen-University/Forge/internal/cache"
	runner "github.com/DanielMellen-University/Forge/internal/run"
)

// runCache shows or clears the output cache next to the build file.
//
//	forge cache [-f file]        show entry count and size
//	forge cache clear [-f file]  remove every entry
func runCache(args []string, stdout, stderr io.Writer) int {
	clear := false
	if len(args) > 0 && args[0] == "clear" {
		clear = true
		args = args[1:]
	}
	fs := flag.NewFlagSet("cache", flag.ContinueOnError)
	file := fileFlag(fs)
	if done, code := parseFlags(fs, args, stderr); done {
		return code
	}
	dir, err := runner.Dir(*file)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	if clear {
		entries, _, err := cache.Stats(dir)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return ExitError
		}
		if err := cache.Clear(dir); err != nil {
			fmt.Fprintln(stderr, err)
			return ExitError
		}
		fmt.Fprintf(stdout, "forge: cleared %d cache %s\n", entries, plural(entries, "entry", "entries"))
		return ExitOK
	}
	entries, bytes, err := cache.Stats(dir)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return ExitError
	}
	fmt.Fprintf(stdout, "forge: %d cache %s, %d bytes in %s\n",
		entries, plural(entries, "entry", "entries"), bytes, cache.Dir(dir))
	return ExitOK
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
