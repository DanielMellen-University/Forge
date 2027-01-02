package cache

import (
	"errors"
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
	return restoreWithLock(dir, key, outputs, lockEntry)
}

func restoreWithLock(dir, key string, outputs []string, acquire func(string, string) (func(), error)) (bool, error) {
	if len(outputs) == 0 || checkKey(key) != nil {
		return false, nil
	}
	root, exists, err := cacheRoot(dir, false)
	if err != nil || !exists {
		return false, nil
	}
	entry := filepath.Join(root, key)
	if exists, err := directoryPresent(entry); err != nil || !exists {
		return false, nil
	}
	// Keep the validated generation stable until all output copies finish.
	unlock, lockErr := acquire(dir, key)
	var readOnly *lockStorageUnavailable
	if lockErr == nil {
		defer unlock()
	} else if !errors.As(lockErr, &readOnly) {
		return false, nil
	}
	// Check the current cache location again after a lock wait. This is
	// a static path check, not protection against external ancestor swaps.
	root, exists, err = cacheRoot(dir, false)
	if err != nil || !exists {
		return false, nil
	}
	entry = filepath.Join(root, key)
	paths := cleaned(outputs)
	if readOnly != nil {
		return restoreReadOnly(dir, entry, paths)
	}
	m, status, err := inspectEntry(entry, paths)
	if err != nil || status != entryHealthy {
		return false, nil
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
