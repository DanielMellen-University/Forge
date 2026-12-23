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
