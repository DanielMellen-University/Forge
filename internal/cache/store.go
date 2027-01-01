package cache

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/DanielMellen-University/Forge/internal/buildfile"
	"github.com/DanielMellen-University/Forge/internal/state"
)

// Has reports whether an entry exists for key.
func Has(dir, key string) bool {
	if checkKey(key) != nil {
		return false
	}
	root, exists, err := cacheRoot(dir, false)
	if err != nil || !exists {
		return false
	}
	entry := filepath.Join(root, key)
	if exists, err := directoryPresent(entry); err != nil || !exists {
		return false
	}
	info, err := os.Lstat(filepath.Join(entry, manifestName))
	return err == nil && info.Mode().IsRegular()
}

// Store copies the task's outputs into the cache under key. It reports
// false, without an error, when there is nothing to store: no outputs,
// an output the task did not create, or an entry that is already healthy.
func Store(dir, key, task string, outputs []string) (bool, error) {
	if len(outputs) == 0 {
		return false, nil
	}
	if err := checkKey(key); err != nil {
		return false, err
	}
	paths := cleaned(outputs)
	root, observed, err := cacheRoot(dir, false)
	if err != nil {
		return false, err
	}
	status := entryAbsent
	if observed {
		unlock, err := lockEntry(dir, key)
		if err != nil {
			return false, err
		}
		defer unlock()
		_, status, err = inspectEntry(filepath.Join(root, key), paths)
		if err != nil || status == entryHealthy {
			return false, err
		}
	}
	m, ready, err := outputManifest(dir, task, paths)
	if err != nil || !ready {
		return false, err
	}
	if !observed {
		root, _, err = cacheRoot(dir, true)
		if err != nil {
			return false, err
		}
		unlock, err := lockEntry(dir, key)
		if err != nil {
			return false, err
		}
		defer unlock()
		// A competing build may have created this cache since the miss.
		_, status, err = inspectEntry(filepath.Join(root, key), paths)
		if err != nil || status == entryHealthy {
			return false, err
		}
	}
	if status == entryDamaged {
		// Replacement is added once readers and writers share this guard.
		return false, nil
	}
	tmp, err := stageEntry(dir, root, m)
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tmp)
	// Rename into place so a reader never sees a half written entry.
	// If another task stored the same key first, keep theirs.
	if err := os.Rename(tmp, entryDir(dir, key)); err != nil {
		_, status, inspectErr := inspectEntry(filepath.Join(root, key), paths)
		if inspectErr == nil && status == entryHealthy {
			return false, nil
		}
		return false, errors.Join(err, inspectErr)
	}
	return true, nil
}

const stagePrefix = ".stage-"

// outputManifest inspects every declared output before creating cache state.
func outputManifest(dir, task string, paths []string) (manifest, bool, error) {
	m := manifest{Version: manifestVersion, Task: task}
	for _, p := range paths {
		full := filepath.Join(dir, state.LocalPath(p))
		info, err := os.Stat(full)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return manifest{}, false, nil
			}
			return manifest{}, false, err
		}
		if !info.Mode().IsRegular() {
			return manifest{}, false, fmt.Errorf("%s: is not a regular file", p)
		}
		m.Outputs = append(m.Outputs, storedOutput{
			Path: p,
			Mode: uint32(info.Mode().Perm()),
		})
	}
	return m, true, nil
}

// stageEntry assembles a complete manifest and its blobs in a fresh
// sibling of the destination. The caller owns the returned directory.
func stageEntry(dir, root string, m manifest) (string, error) {
	tmp, err := os.MkdirTemp(root, stagePrefix)
	if err != nil {
		return "", err
	}
	complete := false
	defer func() {
		if !complete {
			os.RemoveAll(tmp)
		}
	}()
	for i, out := range m.Outputs {
		src := filepath.Join(dir, state.LocalPath(out.Path))
		dst := filepath.Join(tmp, strconv.Itoa(i))
		if err := copyFile(src, dst, 0o644); err != nil {
			return "", err
		}
		// Hash what will be published, not a separate read of a source
		// that may have changed while the output was being copied.
		hash, err := hashPath(dst)
		if err != nil {
			return "", err
		}
		if hash == state.Missing {
			return "", fmt.Errorf("%s: staged cache blob is missing", out.Path)
		}
		m.Outputs[i].Hash = hash
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmp, manifestName), append(data, '\n'), 0o644); err != nil {
		return "", err
	}
	complete = true
	return tmp, nil
}

// cleaned returns output paths cleaned and sorted, the order used in
// manifests and keys.
func cleaned(outputs []string) []string {
	paths := make([]string, 0, len(outputs))
	for _, o := range outputs {
		paths = append(paths, buildfile.CleanPath(o))
	}
	sort.Strings(paths)
	return paths
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
