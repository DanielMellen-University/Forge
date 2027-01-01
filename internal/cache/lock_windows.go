package cache

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

const entryLocksSupported = true

var procLockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

func lockFile(f *os.File) error {
	// OpenFile supplies a synchronous handle. Lock one byte at offset
	// zero, waiting without LOCKFILE_FAIL_IMMEDIATELY.
	const lockfileExclusiveLock = 2
	var overlapped syscall.Overlapped
	ok, _, err := procLockFileEx.Call(f.Fd(), lockfileExclusiveLock, 0, 1, 0,
		uintptr(unsafe.Pointer(&overlapped)))
	if ok == 0 {
		return err
	}
	return nil
}

// ERROR_WRITE_PROTECT is returned for a read-only Windows volume.
func lockFilesystemReadOnly(err error) bool { return errors.Is(err, syscall.Errno(19)) }
