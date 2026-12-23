// Package cache stores task outputs under a content key made from the
// task's commands and input contents, so a later build can restore the
// outputs instead of running the task again, even after the outputs
// were deleted or the build state was lost.
package cache

import (
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/state"
)

// DirName is the cache folder inside the state folder.
const DirName = "cache"

// manifestName is the file in each cache entry describing its outputs.
const manifestName = "manifest.json"

// manifestVersion is the cache entry format version. Entries with
// another version are treated as misses.
const manifestVersion = 1

// Dir returns the cache folder for a project folder.
func Dir(dir string) string {
	return filepath.Join(dir, state.DirName, DirName)
}

func entryDir(dir, key string) string {
	return filepath.Join(Dir(dir), key)
}

// manifest describes one cache entry.
type manifest struct {
	Version int            `json:"version"`
	Task    string         `json:"task"`
	Outputs []storedOutput `json:"outputs"`
}

type storedOutput struct {
	// Path is the output path as written in the build file, cleaned.
	Path string `json:"path"`
	// Hash is the SHA-256 of the stored contents.
	Hash string `json:"hash"`
	// Mode is the file permission bits, so a restored program stays
	// executable.
	Mode uint32 `json:"mode"`
}
