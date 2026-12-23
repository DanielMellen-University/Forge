package run

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Status is the outcome of one task in a build report.
type Status string

// Task outcomes recorded in a build report.
const (
	StatusRan      Status = "ran"
	StatusRestored Status = "restored"
	StatusSkipped  Status = "skipped"
	StatusFailed   Status = "failed"
	StatusNotRun   Status = "not-run"
)

// TaskReport is the recorded outcome of one task in a build.
type TaskReport struct {
	Task string `json:"task"`
	// Status is ran, restored, skipped, failed, or not-run.
	Status Status `json:"status"`
	// Reason explains the outcome. For a task that ran or was
	// restored it is the rebuild reason; for a skipped task it is
	// "up to date"; for a task that did not run it names the
	// dependency or failure that stopped it.
	Reason string `json:"reason,omitempty"`
	// Command is the failing command, for a failed task.
	Command []string `json:"command,omitempty"`
	// ExitStatus is the exit status of the failing command, when
	// the command started and exited with one.
	ExitStatus *int `json:"exitStatus,omitempty"`
	// Error is the failure message, for a failed task.
	Error string `json:"error,omitempty"`
	// DurationMs is how long the task ran, in milliseconds. It is
	// zero for tasks that did not run a command.
	DurationMs int64 `json:"durationMs"`
}

// Summary counts task outcomes in a report.
type Summary struct {
	Ran      int `json:"ran"`
	Restored int `json:"restored"`
	Skipped  int `json:"skipped"`
	Failed   int `json:"failed"`
	NotRun   int `json:"notRun"`
}

// Report is the outcome of one build: every task the build needed,
// in dependency order.
type Report struct {
	Target  string       `json:"target"`
	Tasks   []TaskReport `json:"tasks"`
	Summary Summary      `json:"summary"`
}

// Find returns the report entry for name, or nil when the build did
// not need that task.
func (r *Report) Find(name string) *TaskReport {
	if r == nil {
		return nil
	}
	for i := range r.Tasks {
		if r.Tasks[i].Task == name {
			return &r.Tasks[i]
		}
	}
	return nil
}

// summarize recounts the summary from the task entries.
func (r *Report) summarize() {
	r.Summary = Summary{}
	for _, t := range r.Tasks {
		switch t.Status {
		case StatusRan:
			r.Summary.Ran++
		case StatusRestored:
			r.Summary.Restored++
		case StatusSkipped:
			r.Summary.Skipped++
		case StatusFailed:
			r.Summary.Failed++
		case StatusNotRun:
			r.Summary.NotRun++
		}
	}
}

// Text renders the report as readable lines, one per task, with a
// summary line last:
//
//	build report for app:
//	  gen: ran (no previous build recorded)
//	  hello: skipped (up to date)
//	  bad: failed (exit status 3): helper fail
//	summary: 1 ran, 0 restored, 1 skipped, 1 failed, 0 not-run
func (r *Report) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "build report for %s:\n", r.Target)
	for _, t := range r.Tasks {
		fmt.Fprintf(&b, "  %s: %s", t.Task, statusText(t.Status))
		if t.Status == StatusFailed && t.ExitStatus != nil {
			fmt.Fprintf(&b, " (exit status %d)", *t.ExitStatus)
		} else if t.Reason != "" {
			fmt.Fprintf(&b, " (%s)", t.Reason)
		}
		if len(t.Command) > 0 {
			fmt.Fprintf(&b, ": %s", quoteArgs(t.Command))
		} else if t.Status == StatusFailed && t.Error != "" {
			fmt.Fprintf(&b, ": %s", t.Error)
		}
		b.WriteByte('\n')
	}
	s := r.Summary
	fmt.Fprintf(&b, "summary: %d ran, %d restored, %d skipped, %d failed, %d not-run\n",
		s.Ran, s.Restored, s.Skipped, s.Failed, s.NotRun)
	return b.String()
}

// statusText is the human wording for a status in the text report.
func statusText(s Status) string {
	if s == StatusRestored {
		return "restored from cache"
	}
	return string(s)
}

// JSON renders the report as indented JSON for scripts and other
// tools. The shape is the Report struct: target, tasks in
// dependency order, and a summary of outcome counts.
func (r *Report) JSON() ([]byte, error) {
	return json.MarshalIndent(r, "", "  ")
}
