package run

import (
	"fmt"
	"io/fs"
	"syscall"
)

func profileFileLinkCount(_ string, info fs.FileInfo) (uint64, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, fmt.Errorf("cannot read file link count")
	}
	return uint64(stat.Nlink), nil
}
