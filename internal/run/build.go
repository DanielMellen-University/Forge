package run

import (
	"fmt"
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
)

// Build runs target and the tasks it needs, in dependency order.
// It returns the tasks it ran. Nothing runs if the graph has a cycle
// among those tasks.
func (r *Runner) Build(f *buildfile.File, target string) ([]string, error) {
	order, err := graph.Build(f).Needed(target)
	if err != nil {
		return nil, err
	}
	var ran []string
	for _, name := range order {
		fmt.Fprintf(r.Stderr, "forge: running %s\n", name)
		if err := r.Task(f.Task(name)); err != nil {
			return ran, err
		}
		ran = append(ran, name)
	}
	return ran, nil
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
