//go:build !windows

package clean

import (
	"fmt"
	"syscall"
)

type syscallStatfs = syscall.Statfs_t

func statfs(path string, stat *syscallStatfs) error {
	return syscall.Statfs(path, stat)
}

func checkDiskSpaceUnix(target string, needed int64) error {
	var stat syscallStatfs
	if err := statfs(target, &stat); err != nil {
		return nil // don't fail if we can't check
	}
	available := int64(stat.Bavail) * int64(stat.Bsize)
	if available < needed {
		return fmt.Errorf("insufficient space: need %d, have %d", needed, available)
	}
	return nil
}