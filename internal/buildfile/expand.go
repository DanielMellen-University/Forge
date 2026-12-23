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
	return ExpandProfileInputs(fsys, inputs, "")
}

// ExpandProfileInputs does not pick up generated files in broad globs
// unless the input is explicitly rooted in the selected artifact tree.
func ExpandProfileInputs(fsys fs.FS, inputs []Value, outputRoot string) ([]string, error) {
	seen := make(map[string]bool, len(inputs))
	dirs := map[string][]fs.DirEntry{}
	for _, input := range inputs {
		cleaned := CleanPath(input.Text)
		if outputRoot != "" && isProfileOutputPath(cleaned) && !inOutputRoot(cleaned, outputRoot) {
			return nil, errorf(input.Pos, "input is outside the selected profile artifact tree")
		}
		if outputRoot != "" {
			if profilePathHasDevice(cleaned) {
				return nil, errorf(input.Pos, "input path names a reserved Windows device")
			}
			if !portableProfilePath(cleaned, true) {
				return nil, errorf(input.Pos, "input path is not portable in a profile-aware build")
			}
		}
		if !IsInputPattern(cleaned) {
			seen[cleaned] = true
			continue
		}
		walk := expansion{fsys: fsys, parts: strings.Split(cleaned, "/"), matches: seen, dirs: dirs, visited: map[visit]bool{},
			skipProfileOutputs: outputRoot != "" && !inOutputRoot(cleaned, outputRoot)}
		if err := walk.expand(".", 0); err != nil {
			return nil, errorf(input.Pos, "cannot expand input pattern %q: %v", input.Text, err)
		}
	}
	paths := make([]string, 0, len(seen))
	for file := range seen {
		paths = append(paths, file)
	}
	slices.Sort(paths)
	if outputRoot != "" {
		for _, file := range paths {
			if profilePathHasDevice(file) {
				return nil, fmt.Errorf("profile input matched a reserved Windows device name")
			}
			if !portableProfilePath(file, false) {
				return nil, fmt.Errorf("profile input matched a nonportable filesystem name")
			}
		}
	}
	return paths, nil
}

type visit struct {
	dir   string
	index int
}

type expansion struct {
	fsys               fs.FS
	parts              []string
	matches            map[string]bool
	dirs               map[string][]fs.DirEntry
	visited            map[visit]bool
	skipProfileOutputs bool
}

// expand walks only directories that match the next segment,
// rather than enumerating the entire build folder for every pattern.
func (e *expansion) expand(dir string, index int) error {
	key := visit{dir, index}
	if e.visited[key] {
		return nil
	}
	e.visited[key] = true
	part, last := e.parts[index], index == len(e.parts)-1
	if part == "**" && !last {
		if err := e.expand(dir, index+1); err != nil {
			return err
		}
	}
	entries, ok := e.dirs[dir]
	if !ok {
		var err error
		entries, err = fs.ReadDir(e.fsys, dir)
		if errors.Is(err, fs.ErrNotExist) {
			entries = nil
		} else if err != nil {
			return fmt.Errorf("read %q: %w", dir, err)
		}
		e.dirs[dir] = entries
	}
	for _, entry := range entries {
		if dir == "." && (isForgeStateRoot(entry.Name()) ||
			e.skipProfileOutputs && isProfileOutputComponent(entry.Name())) {
			continue
		}
		if part != "**" && !matchSegment(part, entry.Name()) {
			continue
		}
		file := path.Join(dir, entry.Name())
		if entry.IsDir() {
			if part == "**" {
				if err := e.expand(file, index); err != nil {
					return err
				}
			} else if !last {
				if err := e.expand(file, index+1); err != nil {
					return err
				}
			}
		} else if last && entry.Type().IsRegular() {
			e.matches[file] = true
		}
	}
	return nil
}
