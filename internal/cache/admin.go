package cache

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Stats counts the entries in the cache and their total size in bytes.
func Stats(dir string) (entries int, bytes int64, err error) {
	root := Dir(dir)
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if filepath.Dir(path) == root &&
				(strings.HasPrefix(d.Name(), stagePrefix) || strings.HasPrefix(d.Name(), repairPrefix)) {
				return filepath.SkipDir
			}
			if path != root {
				entries++
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		bytes += info.Size()
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return 0, 0, nil
	}
	return entries, bytes, err
}

// Clear removes every cache entry. The next build reruns tasks whose
// outputs are missing or out of date, and stores fresh entries.
func Clear(dir string) error {
	err := os.RemoveAll(Dir(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
