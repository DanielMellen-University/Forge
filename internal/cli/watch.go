package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	runner "github.com/DanielMellen-University/Forge/internal/run"
	"github.com/DanielMellen-University/Forge/internal/watch"
)

type watchOptions struct {
	file     string
	target   string
	jobs     int
	poll     time.Duration
	quiet    time.Duration
	settings settingOverrides
	profile  profileSelection
}

func parseWatch(args []string, stderr io.Writer) (watchOptions, bool, int) {
	fs := flag.NewFlagSet("watch", flag.ContinueOnError)
	file := fileFlag(fs)
	settings := settingsFlag(fs)
	profile := profileFlag(fs)
	jobs := fs.Int("j", 0, "most tasks to run at once, 0 for automatic")
	fs.IntVar(jobs, "jobs", 0, "most tasks to run at once, 0 for automatic")
	poll := fs.Duration("poll", 250*time.Millisecond, "time between input scans")
	quiet := fs.Duration("debounce", 200*time.Millisecond, "quiet period needed before rebuilding")
	rest, done, code := parseFlagsAnywhere(fs, args, stderr, "j", "jobs", "poll", "debounce", "profile")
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
		opts := watchOptions{file: *file, jobs: *jobs, poll: *poll, quiet: *quiet, settings: *settings, profile: *profile}
		if len(rest) == 1 {
			opts.target = rest[0]
		}
		return opts, false, ExitOK
	}
	return watchOptions{}, true, ExitUsage
}

func runWatch(args []string, stdout, stderr io.Writer) int {
	opts, done, code := parseWatch(args, stderr)
	if done {
		return code
	}
	if opts.profile.provided {
		file, err := buildfile.Read(opts.file)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return ExitError
		}
		if _, code := opts.profile.apply("watch", file, stderr); code != ExitOK {
			return code
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	fmt.Fprintf(stderr, "forge: watching %s (Ctrl+C to stop)\n", opts.file)
	newWatchSession(opts, stdout, stderr).Run(ctx, opts.poll)
	return ExitOK
}

func newWatchSession(opts watchOptions, stdout, stderr io.Writer) *watch.Session {
	return watch.New(opts.quiet, func() (watch.Project, error) {
		return watch.ObserveProfile(opts.file, opts.target, opts.profile.name)
	}, func(p watch.Project) error {
		r := runner.Runner{Dir: p.Dir, Stdout: stdout, Stderr: stderr, Jobs: opts.jobs, Settings: opts.settings}
		if _, err := r.Build(p.File, p.Target); err != nil {
			return err
		}
		fmt.Fprintf(stderr, "forge: %s done\n", p.Target)
		return nil
	}, func(err error) {
		fmt.Fprintf(stderr, "forge watch: %v\n", err)
	})
}
