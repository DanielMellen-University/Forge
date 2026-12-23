//go:build !linux && !windows

package run

import "io/fs"

func profileFileLinkCount(_ string, _ fs.FileInfo) (uint64, error) {
	// Declared output alias checks are verified on the supported CI platforms.
	return 1, nil
}
