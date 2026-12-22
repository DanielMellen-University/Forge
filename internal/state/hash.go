// Package state records what each task looked like the last time it ran
// successfully, so later builds can skip tasks that are up to date.
package state

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
)

// Missing is the hash recorded for a file that does not exist.
const Missing = "missing"

// LocalPath turns a build file path, which always uses '/', into a path
// in the file system of the current platform, relative to the build
// file's folder.
func LocalPath(p string) string {
	return filepath.FromSlash(buildfile.CleanPath(p))
}

// Key returns the name a build file path is stored under in the state:
// cleaned, with '/' separators, so state written on Windows reads the
// same on Linux.
func Key(p string) string {
	return buildfile.CleanPath(p)
}

// HashFile returns the SHA-256 of the contents of the file at p, given
// as a build file path relative to dir. A file that does not exist
// returns Missing. A directory is an error, because a task cannot read
// or write a directory as a file.
func HashFile(dir, p string) (string, error) {
	full := filepath.Join(dir, LocalPath(p))
	f, err := os.Open(full)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Missing, nil
		}
		return "", fmt.Errorf("%s: %w", Key(p), err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return "", fmt.Errorf("%s: %w", Key(p), err)
	}
	if info.IsDir() {
		return "", fmt.Errorf("%s: is a directory", Key(p))
	}
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("%s: %w", Key(p), err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
