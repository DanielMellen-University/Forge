package cli

import (
	"flag"
	"fmt"
	"io"
	"time"
)

type watchOptions struct {
	file   string
	target string
	jobs   int
	poll   time.Duration
	quiet  time.Duration
}

func parseWatch(args []string, stderr io.Writer) (watchOptions, bool, int) {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	file := fileFlag(fs)
	jobs := fs.Int("j", 0, "most tasks to run at once, 0 for automatic")
	fs.IntVar(jobs, "jobs", 0, "most tasks to run at once, 0 for automatic")
	poll := fs.Duration("poll", 250*time.Millisecond, "time between input scans")
	quiet := fs.Duration("debounce", 200*time.Millisecond, "quiet period needed before rebuilding")
	rest, done, code := parseFlagsAnywhere(fs, args, stderr, "j", "jobs", "poll", "debounce")
	if done {
		return watchOptions{}, true, code
	}
	switch {
	case *jobs < 0:
		fmt.Fprintf(stderr, "forge watch: -j must be 0 or more, got %d\n", *jobs)
	case *poll <= 0:
		fmt.Fprintln(stderr, "forge watch: --poll must be positive")
	case *quiet < 0:
		fmt.Fprintln(stderr, "forge watch: --debounce must be 0 or more")
	case len(rest) > 1:
		fmt.Fprintf(stderr, "forge watch: expected at most one task, got %d\n", len(rest))
	default:
		opts := watchOptions{file: *file, jobs: *jobs, poll: *poll, quiet: *quiet}
		if len(rest) == 1 {
			opts.target = rest[0]
		}
		return opts, false, ExitOK
	}
	return watchOptions{}, true, ExitUsage
}
