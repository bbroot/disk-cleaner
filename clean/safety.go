package clean

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// VerifyMove verifies that a moved file matches the source hash.
func VerifyMove(src, dst string) error {
	srcHash, err := hashFile(src)
	if err != nil {
		return fmt.Errorf("hash source: %w", err)
	}
	dstHash, err := hashFile(dst)
	if err != nil {
		return fmt.Errorf("hash target: %w", err)
	}
	if srcHash != dstHash {
		return fmt.Errorf("hash mismatch: source %s, target %s", srcHash, dstHash)
	}
	return nil
}

// CheckDiskSpace checks if target directory has enough space.
func CheckDiskSpace(target string, needed int64) error {
	if runtime.GOOS == "windows" {
		return checkDiskSpaceWindows(target, needed)
	}
	return checkDiskSpaceUnix(target, needed)
}

func checkDiskSpaceWindows(target string, needed int64) error {
	cmd := exec.Command("wmic", "logicaldisk", "where", fmt.Sprintf("Name='%s'", target[:2]), "get", "FreeSpace")
	out, err := cmd.Output()
	if err != nil {
		return nil // don't fail if we can't check
	}
	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var free int64
		if _, err := fmt.Sscanf(line, "%d", &free); err == nil {
			if free < needed {
				return fmt.Errorf("insufficient space: need %d, have %d", needed, free)
			}
			return nil
		}
	}
	return nil
}

// IsAdmin checks if running as admin/root.
func IsAdmin() bool {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("net", "session")
		return cmd.Run() == nil
	}
	return os.Geteuid() == 0
}

// MoveToRecycleBin moves a file to the recycle bin (Windows) or trash (Unix).
func MoveToRecycleBin(path string) error {
	if runtime.GOOS == "windows" {
		return moveToRecycleBinWindows(path)
	}
	return moveToTrashUnix(path)
}

func moveToRecycleBinWindows(path string) error {
	// use PowerShell to move to recycle bin
	cmd := exec.Command("powershell", "-Command",
		fmt.Sprintf(`$shell = New-Object -ComObject Shell.Application; $recycleBin = $shell.NameSpace(0xa); $recycleBin.MoveHere('%s')`, path))
	return cmd.Run()
}

func moveToTrashUnix(path string) error {
	home, _ := os.UserHomeDir()
	trash := filepath.Join(home, ".local", "share", "Trash", "files")
	os.MkdirAll(trash, 0755)
	dst := filepath.Join(trash, filepath.Base(path))
	return os.Rename(path, dst)
}