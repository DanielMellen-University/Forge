package buildfile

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
	for _, s := range f.Settings {
		if !ValidSettingName(s.Name.Text) {
			errs = append(errs, errorf(s.Name.Pos, "invalid setting name %q", s.Name.Text))
		}
	}
	return errs
}
