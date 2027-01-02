package cache

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/DanielMellen-University/Forge/internal/state"
)

// restoreReadOnly never writes in the cache. It holds one cache directory
// handle and checks all staged copies against one v1 manifest before
// replacing any output. A missing or changing generation stays a miss.
func restoreReadOnly(dir, entry string, paths []string) (bool, error) {
	info, err := os.Lstat(entry)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}
	snapshot, err := os.OpenRoot(entry)
	if err != nil {
		return false, nil
	}
	defer snapshot.Close()
	actual, err := snapshot.Stat(".")
	if err != nil || !os.SameFile(info, actual) {
		return false, nil
	}
	f := snapshotFile(snapshot, manifestName)
	if f == nil {
		return false, nil
	}
	data, err := io.ReadAll(f)
	f.Close()
	if err != nil {
		return false, nil
	}
	m, ok := parseEntryManifest(data)
	if !ok || !m.matchesOutputs(paths) {
		return false, nil
	}
	return restoreSnapshot(dir, snapshot, m)
}

func snapshotFile(root *os.Root, name string) *os.File {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	f, err := root.Open(name)
	if err != nil {
		return nil
	}
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		f.Close()
		return nil
	}
	return f
}

func restoreSnapshot(dir string, snapshot *os.Root, m manifest) (bool, error) {
	type stagedOutput struct{ temp, dest string }
	staged := make([]stagedOutput, 0, len(m.Outputs))
	defer func() {
		for _, out := range staged {
			removeSnapshotOutput(out.temp)
		}
	}()
	cacheInfo, err := os.Lstat(filepath.Join(dir, state.DirName))
	if err != nil || !cacheInfo.IsDir() || cacheInfo.Mode()&os.ModeSymlink != 0 {
		return false, nil
	}
	for i, out := range m.Outputs {
		dst := state.LocalPath(out.Path)
		head, _, _ := strings.Cut(dst, string(filepath.Separator))
		if !filepath.IsLocal(dst) || dst == "." ||
			strings.EqualFold(strings.TrimRight(head, " ."), state.DirName) {
			return false, nil
		}
		parent := dir
		if rel := filepath.Dir(dst); rel != "." {
			for _, part := range strings.Split(rel, string(filepath.Separator)) {
				parent, _, err = cachePath(parent, true, part)
				if err != nil {
					return false, err
				}
				parentInfo, err := os.Lstat(parent)
				if err != nil {
					return false, err
				}
				// Also reject filesystem aliases of the state directory.
				if os.SameFile(cacheInfo, parentInfo) {
					return false, nil
				}
			}
		}
		src := snapshotFile(snapshot, strconv.Itoa(i))
		if src == nil {
			return false, nil
		}
		name, err := stageSnapshotOutput(parent, src, out)
		src.Close()
		if err != nil || name == "" {
			return false, err
		}
		staged = append(staged, stagedOutput{name, filepath.Join(dir, dst)})
	}
	for _, out := range staged {
		if err := os.Rename(out.temp, out.dest); err != nil {
			return false, err
		}
	}
	return true, nil
}

type snapshotReadError struct{ error }

type snapshotReader struct{ io.Reader }

func (r snapshotReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = &snapshotReadError{error: err}
	}
	return n, err
}

// stageSnapshotOutput verifies what was actually copied. Read failures
// mean a cache miss, while errors writing the output are reported.
func stageSnapshotOutput(parent string, src *os.File, out storedOutput) (string, error) {
	// The staging directory remains private even when a verified file
	// is given permissive output bits before it can be published.
	staging, err := os.MkdirTemp(parent, ".forge-restore-*")
	if err != nil {
		return "", err
	}
	name := filepath.Join(staging, "output")
	valid := false
	defer func() {
		if !valid {
			removeSnapshotOutput(name)
		}
	}()
	tmp, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", err
	}
	_, copyErr := io.Copy(tmp, snapshotReader{Reader: src})
	closeErr := tmp.Close()
	var readErr *snapshotReadError
	if errors.As(copyErr, &readErr) {
		return "", closeErr
	}
	if err := errors.Join(copyErr, closeErr); err != nil {
		return "", err
	}
	hash, err := hashPath(name)
	if err != nil {
		return "", err
	}
	if hash == state.Missing || hash != out.Hash {
		return "", nil
	}
	mode := os.FileMode(out.Mode)
	if mode == 0 {
		mode = 0o644
	}
	if err := os.Chmod(name, mode); err != nil {
		return "", err
	}
	valid = true
	return name, nil
}

// Only the file and its own temporary parent can be removed here.
func removeSnapshotOutput(path string) {
	os.Remove(path)
	os.Remove(filepath.Dir(path))
}
