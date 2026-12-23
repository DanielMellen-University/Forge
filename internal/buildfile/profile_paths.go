package buildfile

import (
	"strings"
	"unicode"
)

func inOutputRoot(path, root string) bool {
	return root != "" && (path == root || strings.HasPrefix(path, root+"/"))
}

func isProfileOutputComponent(component string) bool {
	// Windows may ignore trailing dots and spaces in ordinary paths.
	return strings.EqualFold(strings.TrimRight(component, " ."), ProfileOutputDirectory)
}

func isProfileOutputPath(path string) bool {
	first, _, _ := strings.Cut(CleanPath(path), "/")
	return isProfileOutputComponent(first)
}

func portableProfilePath(path string, inputPattern bool) bool {
	forbidden := "\\<>:\"|?"
	if !inputPattern {
		forbidden += "*"
	}

	for _, part := range strings.Split(CleanPath(path), "/") {
		if part == "." || part == ".." || strings.TrimRight(part, " .") != part ||
			windowsDevice(part) || strings.ContainsAny(part, forbidden) ||
			strings.IndexFunc(part, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

func profilePathHasDevice(path string) bool {
	for _, part := range strings.Split(CleanPath(path), "/") {
		if windowsDevice(part) {
			return true
		}
	}
	return false
}

func validateProfilePaths(file *File) []*Error {
	if len(file.Profiles) == 0 {
		return nil
	}
	var errs []*Error
	seen := map[string]string{}
	for _, task := range file.Tasks {
		for _, group := range []struct {
			outputs bool
			paths   []Value
		}{{false, task.Inputs}, {true, task.Outputs}} {
			for _, value := range group.paths {
				cleaned := CleanPath(value.Text)
				if strings.Contains(cleaned, ProfileOutputToken) &&
					(!strings.HasPrefix(cleaned, ProfileOutputToken+"/") || strings.Count(cleaned, ProfileOutputToken) != 1) {
					errs = append(errs, errorf(value.Pos, "use {{out}} as the first path component, followed by a path"))
				}
				if isProfileOutputPath(cleaned) {
					errs = append(errs, errorf(value.Pos, "forge-out is reserved for profile artifacts; use {{out}}/ instead"))
				}
				if !group.outputs {
					if profilePathHasDevice(cleaned) {
						errs = append(errs, errorf(value.Pos, "input path names a reserved Windows device"))
					} else if !portableProfilePath(cleaned, true) {
						errs = append(errs, errorf(value.Pos, "input path is not portable in a profile-aware build"))
					}
				}
				if group.outputs {
					first, _, _ := strings.Cut(cleaned, "/")
					if strings.EqualFold(strings.TrimRight(first, " ."), ".forge") {
						errs = append(errs, errorf(value.Pos, ".forge is reserved for build state"))
					}
					if !portableProfilePath(cleaned, false) {
						errs = append(errs, errorf(value.Pos, "output path is not portable in a profile-aware build"))
					}
					key := strings.ToUpper(cleaned)
					if existing, ok := seen[key]; ok && existing != cleaned {
						errs = append(errs, errorf(value.Pos, "output paths collide on a case-insensitive filesystem"))
					} else {
						seen[key] = cleaned
					}
				}
			}
		}
	}
	return errs
}

// CheckProfileTaskOutputs keeps named-profile writes within their own
// declared artifact tree. It does not sandbox trusted task commands.
func (f *File) CheckProfileTaskOutputs(task *Task) error {
	if f.ProfileName() == "" {
		return nil
	}
	root := f.ProfileOutputRoot()
	for _, output := range task.Outputs {
		if !strings.HasPrefix(CleanPath(output.Text), root+"/") {
			return errorf(output.Pos, "task %q must declare its outputs under {{out}}/ for profile %q", task.Name, f.ProfileName())
		}
	}
	return nil
}

// ProfileInputAllows makes declared dependency matching agree with the
// profile-aware wildcard walk.
func ProfileInputAllows(input, candidate, root string) bool {
	return root == "" || !isProfileOutputPath(candidate) ||
		inOutputRoot(CleanPath(input), root) && inOutputRoot(CleanPath(candidate), root)
}
