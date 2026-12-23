package buildfile

import "strings"

// ValidProfileName allows a portable directory segment. The name
// default belongs to unselected builds, not a named profile.
func ValidProfileName(name string) bool {
	if len(name) == 0 || len(name) > 32 || name[0] < 'a' || name[0] > 'z' || name == "default" {
		return false
	}
	for _, c := range name[1:] {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return !windowsDevice(name)
}

// windowsDevice conservatively rejects device basenames with extensions
// on every platform. Win32 also disregards spaces before a basename's dot.
func windowsDevice(component string) bool {
	name := component
	if split := strings.IndexAny(name, ".:"); split >= 0 {
		name = name[:split]
	}
	name = strings.ToLower(strings.TrimRight(name, " "))
	switch name {
	case "con", "prn", "aux", "nul", "conin$", "conout$":
		return true
	}
	if !strings.HasPrefix(name, "com") && !strings.HasPrefix(name, "lpt") {
		return false
	}
	suffix := name[3:]
	return len(suffix) == 1 && suffix[0] >= '0' && suffix[0] <= '9' ||
		suffix == "¹" || suffix == "²" || suffix == "³"
}

func validateProfiles(file *File) []*Error {
	var errs []*Error
	seen := map[string]Pos{}
	for _, profile := range file.Profiles {
		name := profile.Name.Text
		if !ValidProfileName(name) {
			errs = append(errs, errorf(profile.Name.Pos, "invalid or reserved profile name %q", name))
		}
		if first, duplicate := seen[name]; duplicate {
			errs = append(errs, errorf(profile.Name.Pos, "profile %q is defined more than once (first at line %d)", name, first.Line))
		} else {
			seen[name] = profile.Name.Pos
		}
		if profile.Default != nil && file.Task(profile.Default.Text) == nil {
			errs = append(errs, errorf(profile.Default.Pos, "default task %q for profile %q is not defined", profile.Default.Text, name))
		}
		errs = append(errs, validateSettings(&File{Settings: profile.Settings})...)
		visible := make(map[string]Pos, len(file.Settings)+len(profile.Settings))
		for _, s := range file.Settings {
			visible[s.Name.Text] = s.Name.Pos
		}
		for _, s := range profile.Settings {
			visible[s.Name.Text] = s.Name.Pos
		}
		errs = append(errs, validateEnv(&Task{Name: name, Env: profile.Env}, visible)...)
	}
	return errs
}
