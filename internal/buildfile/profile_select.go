package buildfile

import (
	"fmt"
	"slices"
	"strings"
)

// ProfileOutputDirectory is reserved for the artifacts of profile-aware builds.
const ProfileOutputDirectory = "forge-out"

// ProfileOutputToken expands as literal text, not shell substitution.
const ProfileOutputToken = "{{out}}"

// UnknownProfile identifies a missing profile without echoing malformed names.
type UnknownProfile struct{ Name string }

func (err *UnknownProfile) Error() string {
	if !ValidProfileName(err.Name) {
		return "unknown or invalid profile name; use a declared lowercase profile"
	}
	return fmt.Sprintf("unknown profile %q", err.Name)
}

// ProfileName is empty for an unselected build.
func (f *File) ProfileName() string { return f.profileName }

// ProfileOutputRoot is a slash-separated project-relative directory, or
// empty for a build file which has no profiles.
func (f *File) ProfileOutputRoot() string { return f.profileOutputRoot }

// SelectProfile returns a resolved view without modifying the source file.
func (f *File) SelectProfile(name string) (*File, error) {
	if len(f.Profiles) == 0 {
		if name == "" || name == f.profileName {
			return f, nil
		}
		return nil, &UnknownProfile{Name: name}
	}
	selected := *f
	selected.Profiles = nil
	selected.profileOutputRoot = ProfileOutputDirectory + "/default"
	if name == "" {
		selected.expandProfileTasks(nil)
		return &selected, nil
	}
	if !ValidProfileName(name) {
		return nil, &UnknownProfile{Name: name}
	}
	for _, candidate := range f.Profiles {
		if candidate.Name.Text == name {
			selected.profileName = name
			selected.profileOutputRoot = ProfileOutputDirectory + "/" + name
			if candidate.Default != nil {
				root := *candidate.Default
				selected.Default = &root
			}
			selected.Settings = overlayProfileSettings(f.Settings, candidate.Settings)
			selected.expandProfileTasks(candidate.Env)
			return &selected, nil
		}
	}
	return nil, &UnknownProfile{Name: name}
}

func overlayProfileSettings(base, overrides []Setting) []Setting {
	out := slices.Clone(base)
	idx := make(map[string]int, len(base))
	for i, setting := range out {
		idx[setting.Name.Text] = i
	}
	for _, setting := range overrides {
		if i, exists := idx[setting.Name.Text]; exists {
			out[i] = setting
		} else {
			out = append(out, setting)
		}
	}
	return out
}

func overlayProfileEnv(base, overrides []EnvBinding) []EnvBinding {
	out := slices.Clone(base)
	idx := make(map[string]int, len(base))
	for i, binding := range out {
		idx[strings.ToUpper(binding.Name.Text)] = i
	}
	for _, binding := range overrides {
		if i, exists := idx[strings.ToUpper(binding.Name.Text)]; exists {
			// Keep the spelling the existing task already expects on Linux.
			binding.Name.Text = out[i].Name.Text
			out[i] = binding
		} else {
			out = append(out, binding)
		}
	}
	return out
}

func (f *File) expandProfileTasks(overrides []EnvBinding) {
	tasks := make([]*Task, 0, len(f.Tasks))
	for _, original := range f.Tasks {
		task := *original
		task.Env = overlayProfileEnv(task.Env, overrides)
		task.Inputs = expandProfileValues(task.Inputs, f.profileOutputRoot)
		task.Outputs = expandProfileValues(task.Outputs, f.profileOutputRoot)
		task.Commands = slices.Clone(task.Commands)
		for i := range task.Commands {
			task.Commands[i].Args = expandProfileValues(task.Commands[i].Args, f.profileOutputRoot)
		}
		tasks = append(tasks, &task)
	}
	f.Tasks = tasks
}

func expandProfileValues(values []Value, root string) []Value {
	out := slices.Clone(values)
	for i := range out {
		out[i].Text = strings.ReplaceAll(out[i].Text, ProfileOutputToken, root)
	}
	return out
}
