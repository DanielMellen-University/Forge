package buildfile

import "strings"

// checkPath returns why p is not a valid build file path, or "".
// Paths are relative to the build file's folder and always use '/'
// as the separator, so one build file works on Linux and Windows.
func checkPath(p string) string {
	switch {
	case p == "":
		return "path is empty"
	case strings.ContainsRune(p, 0):
		return "path contains a NUL byte"
	case strings.Contains(p, "\\"):
		return "path uses '\\\\', use '/' as the separator"
	case strings.HasPrefix(p, "/"):
		return "path is absolute, use a path relative to the build file"
	case len(p) >= 2 && p[1] == ':' && isDriveLetter(p[0]):
		return "path is absolute, use a path relative to the build file"
	}
	for _, part := range strings.Split(p, "/") {
		if part == ".." {
			return "path contains '..', paths must stay inside the build file's folder"
		}
	}
	return ""
}

func isDriveLetter(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// CleanPath returns p with '.' elements, empty elements, and a trailing
// slash removed, so "./src/main.go" and "src//main.go" name the same file.
func CleanPath(p string) string {
	var parts []string
	for _, part := range strings.Split(p, "/") {
		if part == "" || part == "." {
			continue
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 {
		return "."
	}
	return strings.Join(parts, "/")
}
