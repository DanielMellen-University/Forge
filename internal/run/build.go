package run

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"time"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/cache"
	"github.com/DanielMellen-University/Forge/internal/graph"
	"github.com/DanielMellen-University/Forge/internal/state"
)

// taskResult is the outcome of one task that ran in a goroutine.
type taskResult struct {
	name       string
	reason     string
	durationMs int64
	after      state.TaskState
	err        error
}

// Build runs target and the tasks it needs, skipping tasks that are up
// to date according to the saved build state. Independent tasks run at
// the same time, up to the runner's concurrency limit. It returns the
// tasks it ran, in dependency order. Nothing runs if the graph has a
// cycle among those tasks.
//
// When a task fails, no new task starts, tasks already running are
// allowed to finish, and the first failure is returned.
func (r *Runner) Build(f *buildfile.File, target string) ([]string, error) {
	r.lastReport = &Report{Target: target, Tasks: []TaskReport{}}
	// Library callers may supply an unresolved file for an ordinary build.
	selected, err := f.SelectProfile("")
	if err != nil {
		return nil, err
	}
	f = selected
	g := graph.Build(f)
	order, err := g.Needed(target)
	if err != nil {
		r.lastReport = &Report{Target: target, Tasks: []TaskReport{}}
		return nil, err
	}
	if f.ProfileOutputRoot() != "" {
		if err := checkProfileStorage(r.Dir, f.ProfileName()); err != nil {
			return nil, err
		}
	}
	settings, err := buildfile.ResolveSettings(f, r.Settings)
	if err != nil {
		r.lastReport = &Report{Target: target, Tasks: []TaskReport{}}
		return nil, err
	}
	environments := make(map[string][]string, len(order))
	for _, name := range order {
		task := f.Task(name)
		if err := f.CheckProfileTaskOutputs(task); err != nil {
			return nil, err
		}
		if f.ProfileOutputRoot() != "" {
			if err := checkProfileFiles(r.Dir, task); err != nil {
				return nil, err
			}
		}
		env, err := buildfile.ResolveEnvironment(task, settings)
		if err != nil {
			r.lastReport = &Report{Target: target, Tasks: []TaskReport{}}
			return nil, err
		}
		environments[name] = env
	}
	// One mutex guards both output streams, so parallel tasks cannot
	// interleave a progress line with command output.
	mu := &sync.Mutex{}
	rr := *r
	rr.Stdout = &syncWriter{mu: mu, w: r.stdout()}
	rr.Stderr = &syncWriter{mu: mu, w: r.stderr()}
	ran, err := rr.build(f, g, target, order, environments)
	r.lastReport = rr.lastReport
	return ran, err
}

func (r *Runner) build(f *buildfile.File, g *graph.Graph, target string, order []string, environments map[string][]string) ([]string, error) {
	profile, outputRoot := f.ProfileName(), f.ProfileOutputRoot()
	st, warn := state.LoadProfile(r.Dir, profile)
	if warn != "" {
		fmt.Fprintf(r.stderr(), "forge: %s\n", warn)
	}
	index := map[string]int{}
	for i, name := range order {
		index[name] = i
	}
	waiting := map[string]int{}
	dependents := map[string][]string{}
	for _, name := range order {
		for _, e := range g.Deps(name) {
			if _, ok := index[e.Dep]; !ok {
				continue
			}
			waiting[name]++
			dependents[e.Dep] = append(dependents[e.Dep], name)
		}
	}
	var ready []string
	for _, name := range order {
		if waiting[name] == 0 {
			ready = append(ready, name)
		}
	}
	jobs := r.effectiveJobs()
	ran := map[string]bool{}
	done := 0
	running := 0
	var failed error
	results := make(chan taskResult, len(order))
	entries := map[string]TaskReport{}
	record := func(e TaskReport) {
		entries[e.Task] = e
	}

	// finish records a completed task and unblocks its dependents.
	finish := func(name string) {
		done++
		for _, dep := range dependents[name] {
			waiting[dep]--
			if waiting[dep] == 0 {
				ready = append(ready, dep)
			}
		}
	}

	for done < len(order) {
		for len(ready) > 0 && running < jobs && failed == nil {
			// Start the ready task declared first, so the start
			// order is deterministic.
			best := 0
			for i, name := range ready {
				if index[name] < index[ready[best]] {
					best = i
				}
			}
			name := ready[best]
			ready = append(ready[:best], ready[best+1:]...)
			t := f.Task(name)
			if outputRoot != "" {
				if err := checkProfileFiles(r.Dir, t); err != nil {
					failed = err
					record(failedEntry(name, "", failed))
					break
				}
			}
			before, err := state.SnapshotWithScope(r.Dir, t, environments[name], outputRoot)
			if err != nil {
				failed = fmt.Errorf("task %q: %w", name, err)
				record(failedEntry(name, "", failed))
				break
			}
			var saved *state.TaskState
			if s, ok := st.Tasks[name]; ok {
				saved = &s
			}
			key := r.cacheKey(t, before, profile)
			reason := state.Check(saved, before, upstreamRan(g, name, ran))
			if reason == "" {
				// Backfill the cache for outputs that are already
				// on disk, for example after the cache was cleared.
				if key != "" && !cache.Has(r.Dir, key) {
					if _, err := cache.Store(r.Dir, key, name, outputPaths(t)); err != nil {
						fmt.Fprintf(r.stderr(), "forge: cannot store %s in cache: %v\n", name, err)
					}
				}
				fmt.Fprintf(r.stderr(), "forge: %s is up to date\n", name)
				record(TaskReport{Task: name, Status: StatusSkipped, Reason: "up to date"})
				finish(name)
				continue
			}
			if key != "" {
				restored, err := cache.Restore(r.Dir, key, outputPaths(t))
				if err != nil {
					fmt.Fprintf(r.stderr(), "forge: cannot restore %s from cache: %v\n", name, err)
				} else if restored {
					fmt.Fprintf(r.stderr(), "forge: %s restored from cache\n", name)
					after, err := state.SnapshotWithScope(r.Dir, t, environments[name], outputRoot)
					if err != nil {
						failed = fmt.Errorf("task %q: %w", name, err)
						record(failedEntry(name, reason, failed))
						break
					}
					after.Inputs = before.Inputs
					st.Tasks[name] = after
					if err := st.SaveProfile(r.Dir, profile); err != nil {
						fmt.Fprintf(r.stderr(), "forge: cannot save build state: %v\n", err)
					}
					record(TaskReport{Task: name, Status: StatusRestored, Reason: reason})
					finish(name)
					continue
				}
			}
			fmt.Fprintf(r.stderr(), "forge: running %s\n", name)
			running++
			go func(name string, t *buildfile.Task, before state.TaskState, key, reason string) {
				start := time.Now()
				elapsed := func() int64 { return time.Since(start).Milliseconds() }
				if err := r.task(t, environments[name]); err != nil {
					results <- taskResult{name: name, reason: reason, durationMs: elapsed(), err: err}
					return
				}
				if outputRoot != "" {
					if err := checkProfileFiles(r.Dir, t); err != nil {
						results <- taskResult{name: name, reason: reason, durationMs: elapsed(), err: err}
						return
					}
				}
				after, err := state.SnapshotWithScope(r.Dir, t, environments[name], outputRoot)
				if err != nil {
					results <- taskResult{name: name, reason: reason, durationMs: elapsed(), err: fmt.Errorf("task %q: %w", name, err)}
					return
				}
				// Inputs are recorded as they were before the run,
				// because a task may rewrite one of its own inputs.
				after.Inputs = before.Inputs
				if key != "" {
					if _, err := cache.Store(r.Dir, key, name, outputPaths(t)); err != nil {
						fmt.Fprintf(r.stderr(), "forge: cannot store %s in cache: %v\n", name, err)
					}
				}
				results <- taskResult{name: name, reason: reason, durationMs: elapsed(), after: after}
			}(name, t, before, key, reason)
		}
		if running == 0 {
			break
		}
		res := <-results
		running--
		if res.err != nil {
			if failed == nil {
				failed = res.err
			}
			e := failedEntry(res.name, res.reason, res.err)
			e.DurationMs = res.durationMs
			record(e)
			done++
			continue
		}
		ran[res.name] = true
		record(TaskReport{Task: res.name, Status: StatusRan, Reason: res.reason, DurationMs: res.durationMs})
		st.Tasks[res.name] = res.after
		if err := st.SaveProfile(r.Dir, profile); err != nil {
			fmt.Fprintf(r.stderr(), "forge: cannot save build state: %v\n", err)
		}
		finish(res.name)
	}
	report := &Report{Target: target, Tasks: []TaskReport{}}
	for _, name := range order {
		e, ok := entries[name]
		if !ok {
			e = TaskReport{Task: name, Status: StatusNotRun, Reason: notRunReason(g, name, entries)}
			entries[name] = e
		}
		report.Tasks = append(report.Tasks, e)
	}
	report.summarize()
	r.lastReport = report
	var ranList []string
	for _, name := range order {
		if ran[name] {
			ranList = append(ranList, name)
		}
	}
	return ranList, failed
}

// outputPaths returns the declared output paths of t.
func outputPaths(t *buildfile.Task) []string {
	paths := make([]string, len(t.Outputs))
	for i, o := range t.Outputs {
		paths[i] = o.Text
	}
	return paths
}

// cacheKey returns the output cache key for t, or "" when the cache is
// off or the task has no outputs to store.
func (r *Runner) cacheKey(t *buildfile.Task, before state.TaskState, profile string) string {
	if r.NoCache || len(t.Outputs) == 0 {
		return ""
	}
	if profile != "" {
		return cache.Key(t.Name, before, outputPaths(t), "forge-profile-v1", profile)
	}
	return cache.Key(t.Name, before, outputPaths(t))
}

// upstreamRan returns the first dependency of name, in graph order,
// that ran in this build, or "".
func upstreamRan(g *graph.Graph, name string, ran map[string]bool) string {
	for _, e := range g.Deps(name) {
		if ran[e.Dep] {
			return e.Dep
		}
	}
	return ""
}

// Dir returns the folder that holds the build file, which is where
// commands run.
func Dir(buildFile string) (string, error) {
	abs, err := filepath.Abs(buildFile)
	if err != nil {
		return "", err
	}
	return filepath.Dir(abs), nil
}

// failedEntry builds the report entry for a task that failed,
// naming the failing command and its exit status when the failure
// came from a command.
func failedEntry(name, reason string, err error) TaskReport {
	e := TaskReport{Task: name, Status: StatusFailed, Reason: reason, Error: err.Error()}
	var te *TaskError
	if errors.As(err, &te) {
		e.Command = te.Command
		e.ExitStatus = te.ExitStatus
	}
	return e
}

// notRunReason explains why a task never started: a dependency
// failed or did not run, or the build stopped after a failure
// elsewhere before this task became ready.
func notRunReason(g *graph.Graph, name string, entries map[string]TaskReport) string {
	for _, e := range g.Deps(name) {
		dep, ok := entries[e.Dep]
		if !ok {
			continue
		}
		if dep.Status == StatusFailed {
			return "dependency failed: " + e.Dep
		}
		if dep.Status == StatusNotRun {
			return "dependency did not run: " + e.Dep
		}
	}
	return "build stopped after a failure"
}
