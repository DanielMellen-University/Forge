package cache

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"

	"github.com/DanielMellen-University/Forge/internal/state"
)

// Restore writes the outputs stored under key back to their declared
// paths. It reports false, without an error, on a cache miss: no
// entry, a damaged entry, an entry for different outputs, or stored
// contents that no longer match their recorded hash. A miss means the
// caller should run the task instead.
func Restore(dir, key string, outputs []string) (bool, error) {
	if len(outputs) == 0 {
		return false, nil
	}
	entry := entryDir(dir, key)
	data, err := os.ReadFile(filepath.Join(entry, manifestName))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, nil
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil || m.Version != manifestVersion {
		return false, nil
	}
	want := cleaned(outputs)
	if len(m.Outputs) != len(want) {
		return false, nil
	}
	for i, out := range m.Outputs {
		if out.Path != want[i] {
			return false, nil
		}
		blob := filepath.Join(entry, strconv.Itoa(i))
		hash, err := hashPath(blob)
		if err != nil || hash != out.Hash {
			return false, nil
		}
	}
	for i, out := range m.Outputs {
		blob := filepath.Join(entry, strconv.Itoa(i))
		dst := filepath.Join(dir, state.LocalPath(out.Path))
		if err := restoreFile(blob, dst, os.FileMode(out.Mode)); err != nil {
			return false, err
		}
	}
	return true, nil
}

// restoreFile copies blob to dst through a temporary file in the same
// folder, so an interrupted restore never leaves a partial output.
func restoreFile(blob, dst string, mode os.FileMode) error {
	if mode == 0 {
		mode = 0o644
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".forge-restore-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	tmp.Close()
	defer os.Remove(name)
	if err := copyFile(blob, name, mode); err != nil {
		return err
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, dst)
}

func hashPath(path string) (string, error) {
	dir, base := filepath.Split(path)
	return state.HashFile(dir, base)
}
