package buildfile

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// ResolveSettings overlays command-line values onto build-file settings.
// A name used only by a task with a fallback can also be overridden.
func ResolveSettings(f *File, overrides map[string]string) (map[string]string, error) {
	values := make(map[string]string, len(f.Settings)+len(overrides))
	for _, s := range f.Settings {
		values[s.Name.Text] = s.Value.Text
	}
	known := make(map[string]bool, len(values))
	for key := range values {
		known[key] = true
	}
	for _, task := range f.Tasks {
		for _, binding := range task.Env {
			if binding.Setting != nil {
				known[binding.Setting.Text] = true
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(overrides)) {
		if !ValidSettingName(name) {
			return nil, fmt.Errorf("invalid setting override name")
		}
		if !known[name] {
			return nil, fmt.Errorf("unknown setting %q", name)
		}
		value := overrides[name]
		if strings.ContainsRune(value, 0) {
			return nil, fmt.Errorf("override for setting %q contains a NUL byte", name)
		}
		values[name] = value
	}
	return values, nil
}

// ResolveEnvironment returns only the explicit KEY=VALUE assignments
// for task, not the inherited environment. It leaves the AST and the
// settings map unmodified, so independent tasks can share them.
func ResolveEnvironment(task *Task, settings map[string]string) ([]string, error) {
	var env []string
	for _, binding := range task.Env {
		value := binding.Value.Text
		if binding.Setting != nil {
			ref := *binding.Setting
			if supplied, found := settings[ref.Text]; found {
				value = supplied
			} else if binding.Value.Pos.Line == 0 {
				return nil, errorf(ref.Pos, "setting %q is not available", ref.Text)
			}
		}
		env = append(env, binding.Name.Text+"="+value)
	}
	slices.Sort(env)
	return env, nil
}
