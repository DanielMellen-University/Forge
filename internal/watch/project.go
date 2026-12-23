package watch

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
)

type plan struct {
	file   *buildfile.File
	dir    string
	source string
	target string
	order  []string
}

func readPlan(path, target string) (plan, error) {
	var p plan
	abs, err := filepath.Abs(path)
	if err != nil {
		return p, err
	}
	src, err := os.ReadFile(abs)
	if err != nil {
		return p, fmt.Errorf("cannot read build file: %w", err)
	}
	f, err := buildfile.ParseValidated(path, src)
	if err != nil {
		return p, err
	}
	if target == "" {
		if f.Default == nil {
			return p, fmt.Errorf("%s: no task given and the build file sets no default", path)
		}
		target = f.Default.Text
	}
	if f.Task(target) == nil {
		return p, fmt.Errorf("%s: unknown task %q", path, target)
	}
	order, err := graph.Build(f).Needed(target)
	if err != nil {
		return p, fmt.Errorf("%s: %w", path, err)
	}
	return plan{file: f, dir: filepath.Dir(abs), source: string(src), target: target, order: order}, nil
}

// paths expands the inputs of just the tasks needed for the selected target.
func (p plan) paths() ([]string, error) {
	var inputs []buildfile.Value
	for _, name := range p.order {
		inputs = append(inputs, p.file.Task(name).Inputs...)
	}
	return buildfile.ExpandInputs(os.DirFS(p.dir), inputs)
}
