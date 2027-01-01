package cache

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/DanielMellen-University/Forge/internal/state"
)

// cachePath checks existing components below the trusted project directory
// without following links. This is a static check of a stable project
// namespace, not a guard against external concurrent ancestor swaps.
func cachePath(dir string, create bool, parts ...string) (string, bool, error) {
	for _, part := range parts {
		dir = filepath.Join(dir, part)
		present, err := directoryPresent(dir)
		if err != nil {
			return "", false, err
		}
		if !present {
			if !create {
				return "", false, nil
			}
			if err := os.Mkdir(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
				return "", false, err
			}
			present, err = directoryPresent(dir)
			if err != nil {
				return "", false, err
			}
			if !present {
				return "", false, &os.PathError{Op: "open cache directory", Path: dir, Err: fs.ErrNotExist}
			}
		}
	}
	return dir, true, nil
}

func directoryPresent(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false, fmt.Errorf("%s: expected a cache directory, not a link or special file", path)
	}
	return true, nil
}

func cacheRoot(dir string, create bool) (string, bool, error) {
	return cachePath(dir, create, state.DirName, DirName)
}

func checkKey(key string) error {
	if key == "." || !filepath.IsLocal(key) || strings.ContainsAny(key, `/\`) {
		return fmt.Errorf("invalid cache key %q", key)
	}
	return nil
}
