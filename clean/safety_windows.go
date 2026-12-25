//go:build windows

package clean

type syscallStatfs struct{}

func statfs(path string, stat *syscallStatfs) error {
	return nil
}

func checkDiskSpaceUnix(target string, needed int64) error {
	return nil // not implemented on Windows
}