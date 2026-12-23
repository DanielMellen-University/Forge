package buildfile

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// ExpandInputs resolves inputs to unique, sorted, slash-separated paths.
// Literal inputs remain in the set, even when they do not exist.
func ExpandInputs(fsys fs.FS, inputs []Value) ([]string, error) {
	seen := make(map[string]bool, len(inputs))
	for _, input := range inputs {
		cleaned := CleanPath(input.Text)
		if !IsInputPattern(cleaned) {
			seen[cleaned] = true
			continue
		}
		if err := expandPattern(fsys, ".", strings.Split(cleaned, "/"), seen); err != nil {
			return nil, errorf(input.Pos, "cannot expand input pattern %q: %v", input.Text, err)
		}
	}
	paths := make([]string, 0, len(seen))
	for file := range seen {
		paths = append(paths, file)
	}
	slices.Sort(paths)
	return paths, nil
}

// expandPattern walks only directories that match the next segment,
// rather than enumerating the entire build folder for every pattern.
func expandPattern(fsys fs.FS, dir string, parts []string, matches map[string]bool) error {
	part, last := parts[0], len(parts) == 1
	if part == "**" && !last {
		if err := expandPattern(fsys, dir, parts[1:], matches); err != nil {
			return err
		}
	}
	entries, err := fs.ReadDir(fsys, dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %q: %w", dir, err)
	}
	for _, entry := range entries {
		if part != "**" && !matchSegment(part, entry.Name()) {
			continue
		}
		file := path.Join(dir, entry.Name())
		if entry.IsDir() {
			if part == "**" && !last {
				if err := expandPattern(fsys, file, parts, matches); err != nil {
					return err
				}
			} else if !last {
				if err := expandPattern(fsys, file, parts[1:], matches); err != nil {
					return err
				}
			}
		} else if last && entry.Type().IsRegular() {
			matches[file] = true
		}
	}
	return nil
}
