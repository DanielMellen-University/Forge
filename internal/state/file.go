package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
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
	return loadAt(dir, Path(dir))
}

// LoadProfile loads the selected named profile's state separately.
func LoadProfile(dir, profile string) (*State, string) {
	path, err := profilePath(dir, profile)
	if err != nil {
		return New(), err.Error()
	}
	return loadAt(dir, path)
}

func profilePath(dir, profile string) (string, error) {
	if profile == "" {
		return Path(dir), nil
	}
	if !buildfile.ValidProfileName(profile) {
		return "", fmt.Errorf("invalid profile state scope")
	}
	return filepath.Join(dir, DirName, "profiles", profile, FileName), nil
}

func loadAt(dir, p string) (*State, string) {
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
	return s.saveAt(Path(dir))
}

// SaveProfile writes only the selected profile's state file.
func (s *State) SaveProfile(dir, profile string) error {
	path, err := profilePath(dir, profile)
	if err != nil {
		return err
	}
	return s.saveAt(path)
}

func (s *State) saveAt(path string) error {
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(parent, "state-*.tmp")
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
	if err := os.Rename(name, path); err != nil {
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
