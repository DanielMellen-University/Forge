package cache

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/DanielMellen-University/Forge/internal/state"
)

const lockDirName = "cache-locks"

// lockEntry takes a cross-process lock on behalf of a key. A bounded
// set of stripes avoids accumulating one lock file for every cache key.
// Lock files remain outside cache/ and must not be unlinked on unlock:
// another build could already be waiting on an open handle to the file.
func lockEntry(dir, key string) (func(), error) {
	if !entryLocksSupported {
		return func() {}, nil
	}
	root, _, err := cachePath(dir, true, state.DirName, lockDirName)
	if err != nil {
		return nil, classifyLockStorageError(err)
	}
	stripe := sha256.Sum256([]byte(key))[0]
	name := filepath.Join(root, fmt.Sprintf("%02x", stripe))
	f, err := openLockFile(name)
	if err != nil {
		return nil, classifyLockStorageError(err)
	}
	if err := lockFile(f); err != nil {
		f.Close()
		return nil, fmt.Errorf("lock cache entry %s: %w", key, err)
	}
	// The operating system releases the lock on close or process exit.
	return func() { f.Close() }, nil
}

func openLockFile(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
	if err == nil || !errors.Is(err, fs.ErrExist) {
		return f, err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s: cache lock is not a regular file", path)
	}
	f, err = os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err == nil && !os.SameFile(info, opened) {
		err = fmt.Errorf("%s: cache lock changed while opening", path)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// lockStorageUnavailable marks only an ordinary filesystem refusal to
// create or open writable lock storage. It is not a rejected lock
// acquisition, unsafe link, or failed metadata inspection.
type lockStorageUnavailable struct{ cause error }

func (e *lockStorageUnavailable) Error() string { return e.cause.Error() }
func (e *lockStorageUnavailable) Unwrap() error { return e.cause }

func classifyLockStorageError(err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) && (pathErr.Op == "open" || pathErr.Op == "mkdir") &&
		(errors.Is(err, fs.ErrPermission) || lockFilesystemReadOnly(err)) {
		return &lockStorageUnavailable{cause: err}
	}
	return err
}
