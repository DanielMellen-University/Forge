package run

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

func checkProfileStorage(dir, profile string) error {
	if err := checkProfilePath(dir, ".forge/cache", true); err != nil {
		return err
	}
	path := ".forge/state.json"
	if profile != "" {
		path = ".forge/profiles/" + profile + "/state.json"
	}
	return checkProfilePath(dir, path, false)
}

func checkProfileFiles(dir string, task *buildfile.Task) error {
	for _, output := range task.Outputs {
		if err := checkProfilePath(dir, buildfile.CleanPath(output.Text), false); err != nil {
			return fmt.Errorf("task %q: %w", task.Name, err)
		}
	}
	return nil
}

// Inspect existing components without following symlinks. Task commands
// are still trusted; this is not a process sandbox or a filesystem lock.
func checkProfilePath(dir, path string, finalDirectory bool) error {
	parts := strings.Split(path, "/")
	current := dir
	for i, part := range parts {
		current = filepath.Join(current, filepath.FromSlash(part))
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("cannot inspect profile path %q: %w", path, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("profile path %q contains a symbolic link", path)
		}
		directory := i+1 < len(parts) || finalDirectory
		if directory && !info.IsDir() || !directory && !info.Mode().IsRegular() {
			return fmt.Errorf("profile path %q is not a regular file with directory parents", path)
		}
		if !directory {
			links, err := profileFileLinkCount(current, info)
			if err != nil {
				return fmt.Errorf("cannot verify profile file %q: %w", path, err)
			}
			if links > 1 {
				return fmt.Errorf("profile file %q has multiple hard links", path)
			}
		}
	}
	return nil
}
