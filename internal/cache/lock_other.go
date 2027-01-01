//go:build !linux && !windows && !darwin && !dragonfly && !freebsd && !netbsd && !openbsd && !illumos

package cache

import (
	"errors"
	"os"
)

const entryLocksSupported = false

func lockFile(*os.File) error { return errors.New("cache locking is unsupported") }

func lockFilesystemReadOnly(error) bool { return false }
