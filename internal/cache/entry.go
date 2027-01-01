package cache

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// readEntryManifest distinguishes a missing or invalid manifest from a
// read failure. A read failure does not establish that an entry is damaged.
func readEntryManifest(entry string) (manifest, bool, error) {
	data, err := os.ReadFile(filepath.Join(entry, manifestName))
	if errors.Is(err, fs.ErrNotExist) {
		return manifest{}, false, nil
	}
	if err != nil {
		return manifest{}, false, err
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil || m.Version != manifestVersion {
		return manifest{}, false, nil
	}
	return m, true, nil
}

// matchesOutputs compares the full path list in its canonical order.
func (m manifest) matchesOutputs(paths []string) bool {
	if len(m.Outputs) != len(paths) {
		return false
	}
	for i, out := range m.Outputs {
		if out.Path != paths[i] {
			return false
		}
	}
	return true
}
