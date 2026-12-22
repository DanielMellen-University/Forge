package run

import (
	"fmt"
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
	"github.com/DanielMellen-University/Forge/internal/state"
)

// Build runs target and the tasks it needs, in dependency order,
// skipping tasks that are up to date according to the saved build
// state. It returns the tasks it ran. Nothing runs if the graph has a
// cycle among those tasks.
func (r *Runner) Build(f *buildfile.File, target string) ([]string, error) {
	g := graph.Build(f)
	order, err := g.Needed(target)
	if err != nil {
		return nil, err
	}
	st, warn := state.Load(r.Dir)
	if warn != "" {
		fmt.Fprintf(r.Stderr, "forge: %s\n", warn)
	}
	ran := map[string]bool{}
	var ranList []string
	for _, name := range order {
		t := f.Task(name)
		before, err := state.Snapshot(r.Dir, t)
		if err != nil {
			return ranList, fmt.Errorf("task %q: %w", name, err)
		}
		var saved *state.TaskState
		if s, ok := st.Tasks[name]; ok {
			saved = &s
		}
		if state.Check(saved, before, upstreamRan(g, name, ran)) == "" {
			fmt.Fprintf(r.Stderr, "forge: %s is up to date\n", name)
			continue
		}
		fmt.Fprintf(r.Stderr, "forge: running %s\n", name)
		if err := r.Task(t); err != nil {
			return ranList, err
		}
		ran[name] = true
		ranList = append(ranList, name)
		after, err := state.Snapshot(r.Dir, t)
		if err != nil {
			return ranList, fmt.Errorf("task %q: %w", name, err)
		}
		// Inputs are recorded as they were before the run, because a
		// task may rewrite one of its own inputs.
		after.Inputs = before.Inputs
		st.Tasks[name] = after
		if err := st.Save(r.Dir); err != nil {
			fmt.Fprintf(r.Stderr, "forge: cannot save build state: %v\n", err)
		}
	}
	return ranList, nil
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
