package buildfile

import (
	"io/fs"
	"slices"
)

// ExpandInputs resolves inputs to unique, sorted, slash-separated paths.
// Literal inputs remain in the set, even when they do not exist.
func ExpandInputs(fsys fs.FS, inputs []Value) ([]string, error) {
	seen := make(map[string]bool, len(inputs))
	for _, input := range inputs {
		seen[CleanPath(input.Text)] = true
	}
	paths := make([]string, 0, len(seen))
	for file := range seen {
		paths = append(paths, file)
	}
	slices.Sort(paths)
	return paths, nil
}
