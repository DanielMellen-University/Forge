package buildfile

import "strings"

// matchSegment matches '*' against zero or more characters in one path
// segment. Everything else is literal, including '?', '[' and ']'.
func matchSegment(pattern, name string) bool {
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return name == pattern
	}
	prefix, suffix := parts[0], parts[len(parts)-1]
	if len(name) < len(prefix)+len(suffix) || !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
		return false
	}
	name = name[len(prefix) : len(name)-len(suffix)]
	for _, part := range parts[1 : len(parts)-1] {
		at := strings.Index(name, part)
		if at < 0 {
			return false
		}
		name = name[at+len(part):]
	}
	return true
}

// IsInputPattern reports whether an input uses wildcard syntax.
func IsInputPattern(input string) bool {
	return strings.Contains(input, "*")
}

// MatchInput matches a slash-separated input against a slash-separated
// file path. Matching is case sensitive on all platforms.
func MatchInput(input, file string) bool {
	parts := strings.Split(CleanPath(input), "/")
	names := strings.Split(CleanPath(file), "/")
	if len(parts) != len(names) {
		return false
	}
	for i, part := range parts {
		if !matchSegment(part, names[i]) {
			return false
		}
	}
	return true
}
