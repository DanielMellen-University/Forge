package buildfile

import (
	"fmt"
	"os"
	"sort"
)

// DefaultName is the build file forge looks for in the current folder.
const DefaultName = "forge.build"

// Read parses and validates the build file at path.
func Read(path string) (*File, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read build file: %w", err)
	}
	return ParseValidated(path, src)
}

// ParseValidated parses and validates an already read build file, keeping
// diagnostics in file order as Read does.
func ParseValidated(path string, src []byte) (*File, error) {
	f, err := Parse(path, src)
	if err != nil {
		return nil, err
	}
	if errs := Validate(f); len(errs) > 0 {
		sort.SliceStable(errs, func(i, j int) bool {
			a, b := errs[i].Pos, errs[j].Pos
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			return a.Col < b.Col
		})
		return nil, Errors(errs)
	}
	return f, nil
}
