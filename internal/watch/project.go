package watch

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/graph"
	"github.com/DanielMellen-University/Forge/internal/state"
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
	generated := map[string]bool{}
	for _, name := range p.order {
		t := p.file.Task(name)
		inputs = append(inputs, t.Inputs...)
		for _, output := range t.Outputs {
			generated[buildfile.CleanPath(output.Text)] = true
		}
	}
	paths, err := buildfile.ExpandInputs(os.DirFS(p.dir), inputs)
	if err != nil {
		return nil, err
	}
	// The runner already orders producers before consumers. Watching
	// their declared outputs would feed our own writes back into watch.
	return slices.DeleteFunc(paths, func(path string) bool { return generated[path] }), nil
}

func hashInput(dir, input string) (string, error) {
	info, err := os.Stat(filepath.Join(dir, state.LocalPath(input)))
	if errors.Is(err, fs.ErrNotExist) {
		return state.Missing, nil
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", input, err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s: not a regular file", input)
	}
	return state.HashFile(dir, input)
}
