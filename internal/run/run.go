// Package run executes task commands.
package run

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// Runner executes commands in a working directory.
type Runner struct {
	Dir    string
	Stdout io.Writer
	Stderr io.Writer
	// Jobs is the most tasks that may run at the same time during a
	// build. Zero or less means automatic, based on the number of
	// CPUs. One runs tasks strictly in dependency order.
	Jobs int
	// NoCache turns off the output cache: tasks always run when they
	// are out of date, and their outputs are not stored.
	NoCache bool
	// Settings overrides values declared or referenced in the build file.
	// Build resolves them once before running any task.
	Settings map[string]string
	// lastReport is the report of the most recent Build.
	lastReport *Report
}

// LastReport returns the report of the most recent Build, or nil
// when this runner has not built anything yet. The report covers
// every task the build needed, in dependency order, and is set even
// when the build failed.
func (r *Runner) LastReport() *Report {
	return r.lastReport
}

func (r *Runner) stdout() io.Writer {
	if r.Stdout == nil {
		return io.Discard
	}
	return r.Stdout
}

func (r *Runner) stderr() io.Writer {
	if r.Stderr == nil {
		return io.Discard
	}
	return r.Stderr
}

// TaskError says which task failed and why.
type TaskError struct {
	Task    string
	Command []string
	// ExitStatus is the failing command's exit status, or nil when
	// the command could not be started.
	ExitStatus *int
	Err        error
}

func (e *TaskError) Error() string {
	return fmt.Sprintf("task %q failed: %s: %v", e.Task, quoteArgs(e.Command), e.Err)
}

func (e *TaskError) Unwrap() error { return e.Err }

// Task runs the commands of t in order and stops at the first failure.
func (r *Runner) Task(t *buildfile.Task) error {
	env, err := buildfile.ResolveEnvironment(t, nil)
	if err != nil {
		return err
	}
	return r.task(t, env)
}

func (r *Runner) task(t *buildfile.Task, env []string) error {
	for _, c := range t.Commands {
		args := make([]string, len(c.Args))
		for i, a := range c.Args {
			args[i] = a.Text
		}
		fmt.Fprintf(r.stderr(), "  %s\n", quoteArgs(args))
		if err := r.command(args, env); err != nil {
			te := &TaskError{Task: t.Name, Command: args, Err: err}
			var ce *commandError
			if errors.As(err, &ce) {
				code := ce.exitStatus
				te.ExitStatus = &code
			}
			return te
		}
	}
	return nil
}

// commandError is a command that started and exited nonzero.
type commandError struct {
	exitStatus int
}

func (e *commandError) Error() string {
	return fmt.Sprintf("exit status %d", e.exitStatus)
}

func (r *Runner) command(args, env []string) error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = r.Dir
	if len(env) != 0 {
		// os/exec uses the last value for duplicate keys, including
		// case-insensitive matches on Windows. Never change os.Environ.
		cmd.Env = append(cmd.Environ(), env...)
	}
	cmd.Stdout = r.stdout()
	cmd.Stderr = r.stderr()
	cmd.Stdin = os.Stdin
	err := cmd.Run()
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return &commandError{exitStatus: exitErr.ExitCode()}
	}
	return err
}

func quoteArgs(args []string) string {
	out := make([]string, len(args))
	for i, a := range args {
		if a == "" || strings.ContainsAny(a, " \t\"") {
			a = "\"" + a + "\""
		}
		out[i] = a
	}
	return strings.Join(out, " ")
}
