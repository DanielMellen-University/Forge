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

// readEntryManifest distinguishes a missing or invalid manifest from a
// read failure. A read failure does not establish that an entry is damaged.
func readEntryManifest(entry string) (manifest, bool, error) {
	path := filepath.Join(entry, manifestName)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return manifest{}, false, nil
	}
	if err != nil {
		return manifest{}, false, err
	}
	if !info.Mode().IsRegular() {
		return manifest{}, false, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return manifest{}, false, nil
	}
	if err != nil {
		return manifest{}, false, err
	}
	m, ok := parseEntryManifest(data)
	return m, ok, nil
}

func parseEntryManifest(data []byte) (manifest, bool) {
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil || m.Version != manifestVersion {
		return manifest{}, false
	}
	return m, true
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

// validBlobs checks that every manifest record names a real regular
// blob with the recorded contents. Missing is not a SHA-256 digest.
func (m manifest) validBlobs(entry string) (bool, error) {
	for i, out := range m.Outputs {
		blob := filepath.Join(entry, strconv.Itoa(i))
		info, err := os.Lstat(blob)
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		if !info.Mode().IsRegular() {
			return false, nil
		}
		hash, err := hashPath(blob)
		if err != nil {
			return false, err
		}
		if hash == state.Missing || hash != out.Hash {
			return false, nil
		}
	}
	return true, nil
}

type entryStatus uint8

const (
	entryAbsent entryStatus = iota
	entryDamaged
	entryHealthy
)

// inspectEntry checks the same complete v1 entry for stores and restores.
// Only a confirmed miss is repairable; unexpected I/O is not evidence of damage.
func inspectEntry(entry string, paths []string) (manifest, entryStatus, error) {
	exists, err := directoryPresent(entry)
	if err != nil || !exists {
		return manifest{}, entryAbsent, err
	}
	m, valid, err := readEntryManifest(entry)
	if err != nil || !valid || !m.matchesOutputs(paths) {
		return manifest{}, entryDamaged, err
	}
	valid, err = m.validBlobs(entry)
	if err != nil || !valid {
		return manifest{}, entryDamaged, err
	}
	return m, entryHealthy, nil
}
