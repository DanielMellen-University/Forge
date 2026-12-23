package buildfile

import "strings"

// ValidSettingName reports whether name can be used in a setting
// declaration, in a task reference or on the command line.
func ValidSettingName(name string) bool {
	return validName(name, true)
}

func validName(name string, punctuation bool) bool {
	if name == "" {
		return false
	}
	for i, c := range name {
		if c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			continue
		}
		if i > 0 && (c >= '0' && c <= '9' || punctuation && (c == '-' || c == '.')) {
			continue
		}
		return false
	}
	return true
}

func validateSettings(f *File) []*Error {
	var errs []*Error
	seen := map[string]Pos{}
	for _, s := range f.Settings {
		if !ValidSettingName(s.Name.Text) {
			errs = append(errs, errorf(s.Name.Pos, "invalid setting name %q", s.Name.Text))
			continue
		}
		if first, duplicate := seen[s.Name.Text]; duplicate {
			errs = append(errs, errorf(s.Name.Pos, "setting %q is defined more than once (first at line %d)", s.Name.Text, first.Line))
			continue
		}
		seen[s.Name.Text] = s.Name.Pos
		if strings.ContainsRune(s.Value.Text, 0) {
			errs = append(errs, errorf(s.Value.Pos, "setting %q contains a NUL byte", s.Name.Text))
		}
	}
	for _, task := range f.Tasks {
		errs = append(errs, validateEnv(task, seen)...)
	}
	return errs
}

func validateEnv(task *Task, settings map[string]Pos) []*Error {
	var errs []*Error
	seen := map[string]Pos{}
	for _, env := range task.Env {
		name := env.Name.Text
		if !validName(name, false) {
			errs = append(errs, errorf(env.Name.Pos, "invalid environment variable name %q", name))
			continue
		}
		// Windows environment names are case-insensitive. Reject
		// conflicting spellings on every platform for a portable build.
		key := strings.ToUpper(name)
		if first, duplicate := seen[key]; duplicate {
			errs = append(errs, errorf(env.Name.Pos, "environment variable %q is set more than once in task %q (first at line %d)", name, task.Name, first.Line))
			continue
		}
		seen[key] = env.Name.Pos
		if strings.ContainsRune(env.Value.Text, 0) {
			errs = append(errs, errorf(env.Value.Pos, "environment value for %q contains a NUL byte", name))
		}
		if env.Setting == nil {
			continue
		}
		ref := *env.Setting
		if !ValidSettingName(ref.Text) {
			errs = append(errs, errorf(ref.Pos, "invalid setting name %q", ref.Text))
		} else if _, declared := settings[ref.Text]; !declared && env.Value.Pos.Line == 0 {
			errs = append(errs, errorf(ref.Pos, "setting %q is not declared and has no default", ref.Text))
		}
	}
	return errs
}
