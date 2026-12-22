package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Path returns the state file path for a project folder.
func Path(dir string) string {
	return filepath.Join(dir, DirName, FileName)
}

// Load reads the state for the project in dir. A missing file gives an
// empty state and no warning. A file that cannot be read, is not valid
// JSON, or has another version gives an empty state and a warning, so
// the build runs every needed task and writes a fresh state.
func Load(dir string) (*State, string) {
	p := Path(dir)
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return New(), ""
		}
		return New(), fmt.Sprintf("cannot read build state %s: %v", rel(dir, p), err)
	}
	var s State
	if err := json.Unmarshal(data, &s); err != nil {
		return New(), fmt.Sprintf("ignoring corrupt build state %s: %v", rel(dir, p), err)
	}
	if s.Version != Version {
		return New(), fmt.Sprintf("ignoring build state %s with version %d, expected %d", rel(dir, p), s.Version, Version)
	}
	if s.Tasks == nil {
		s.Tasks = map[string]TaskState{}
	}
	return &s, ""
}

// Save writes the state for the project in dir. It writes a temporary
// file first and renames it into place, so an interrupted save never
// leaves a half written state file.
func (s *State) Save(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, DirName), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Join(dir, DirName), "state-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, Path(dir)); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

func rel(dir, p string) string {
	r, err := filepath.Rel(dir, p)
	if err != nil {
		return p
	}
	return filepath.ToSlash(r)
}
