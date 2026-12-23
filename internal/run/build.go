package run

import (
	"fmt"
	"path/filepath"
	"sync"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
	"github.com/DanielMellen-University/Forge/internal/state"
)

// taskResult is the outcome of one task that ran in a goroutine.
type taskResult struct {
	name  string
	after state.TaskState
	err   error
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
	g := graph.Build(f)
	order, err := g.Needed(target)
	if err != nil {
		return nil, err
	}
	// One mutex guards both output streams, so parallel tasks cannot
	// interleave a progress line with command output.
	mu := &sync.Mutex{}
	rr := *r
	rr.Stdout = &syncWriter{mu: mu, w: r.stdout()}
	rr.Stderr = &syncWriter{mu: mu, w: r.stderr()}
	return rr.build(f, g, order)
}

func (r *Runner) build(f *buildfile.File, g *graph.Graph, order []string) ([]string, error) {
	st, warn := state.Load(r.Dir)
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
			before, err := state.Snapshot(r.Dir, t)
			if err != nil {
				failed = fmt.Errorf("task %q: %w", name, err)
				break
			}
			var saved *state.TaskState
			if s, ok := st.Tasks[name]; ok {
				saved = &s
			}
			if state.Check(saved, before, upstreamRan(g, name, ran)) == "" {
				fmt.Fprintf(r.stderr(), "forge: %s is up to date\n", name)
				finish(name)
				continue
			}
			fmt.Fprintf(r.stderr(), "forge: running %s\n", name)
			running++
			go func(name string, t *buildfile.Task, before state.TaskState) {
				if err := r.Task(t); err != nil {
					results <- taskResult{name: name, err: err}
					return
				}
				after, err := state.Snapshot(r.Dir, t)
				if err != nil {
					results <- taskResult{name: name, err: fmt.Errorf("task %q: %w", name, err)}
					return
				}
				// Inputs are recorded as they were before the run,
				// because a task may rewrite one of its own inputs.
				after.Inputs = before.Inputs
				results <- taskResult{name: name, after: after}
			}(name, t, before)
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
			done++
			continue
		}
		ran[res.name] = true
		st.Tasks[res.name] = res.after
		if err := st.Save(r.Dir); err != nil {
			fmt.Fprintf(r.stderr(), "forge: cannot save build state: %v\n", err)
		}
		finish(res.name)
	}
	var ranList []string
	for _, name := range order {
		if ran[name] {
			ranList = append(ranList, name)
		}
	}
	return ranList, failed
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
