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
	if IsInputPattern(input) && isForgeStateRoot(names[0]) {
		return false
	}
	// prev[j] means that the pattern prefix already matched the first
	// j names. A recursive star may consume no name, or one more name
	// while remaining on the same pattern segment.
	prev := make([]bool, len(names)+1)
	next := make([]bool, len(names)+1)
	prev[0] = true
	for i, part := range parts {
		last := i == len(parts)-1
		next[0] = part == "**" && !last && prev[0]
		for j, name := range names {
			if part == "**" && last {
				// A terminal recursive star still has to consume the file name.
				next[j+1] = prev[j] || next[j]
			} else if part == "**" {
				next[j+1] = prev[j+1] || next[j]
			} else {
				next[j+1] = prev[j] && matchSegment(part, name)
			}
		}
		prev, next = next, prev
	}
	return prev[len(names)]
}

func checkInputPattern(input string) string {
	for _, part := range strings.Split(input, "/") {
		if part != "**" && strings.Contains(part, "**") {
			return "recursive wildcard '**' must be a whole path segment"
		}
	}
	return ""
}

// isForgeStateRoot checks the reserved build-state directory name consistently
// even on a case-insensitive file system.
func isForgeStateRoot(name string) bool {
	return strings.EqualFold(name, ".forge")
}
