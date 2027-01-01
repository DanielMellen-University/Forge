//go:build linux || darwin || dragonfly || freebsd || netbsd || openbsd || illumos

package cache

import (
	"os"
	"syscall"
)

const entryLocksSupported = true

func lockFile(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
		if err != syscall.EINTR {
			return err
		}
	}
}
