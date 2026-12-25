package scan

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FileCleanResult is the result of a file cleanup scan.
type FileCleanResult struct {
	LargeFiles  []FileEntry `json:"large_files"`
	ByType      []TypeGroup `json:"by_type"`
	OldFiles    []FileEntry `json:"old_files"`
	TotalSize   int64       `json:"total_size"`
	TotalCount  int         `json:"total_count"`
}

// TypeGroup groups files by extension.
type TypeGroup struct {
	Type      string      `json:"type"`
	Count     int         `json:"count"`
	TotalSize int64       `json:"total_size"`
	Files     []FileEntry `json:"files"`
}

// ScanLargeFiles scans for files larger than minSize.
func ScanLargeFiles(dir string, minSize int64) (*FileCleanResult, error) {
	result := &FileCleanResult{}
	byType := make(map[string][]FileEntry)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if info.Size() >= minSize {
			entry := FileEntry{
				Path:     path,
				Size:     info.Size(),
				Modified: info.ModTime().Format(time.RFC3339),
			}
			result.LargeFiles = append(result.LargeFiles, entry)
			result.TotalSize += info.Size()
			result.TotalCount++

			ext := strings.ToLower(filepath.Ext(path))
			byType[ext] = append(byType[ext], entry)
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	for typ, files := range byType {
		group := TypeGroup{Type: typ, Count: len(files)}
		for _, f := range files {
			group.TotalSize += f.Size
		}
		group.Files = files
		result.ByType = append(result.ByType, group)
	}

	return result, nil
}

// ScanOldFiles scans for files not accessed in olderThan duration.
func ScanOldFiles(dir string, olderThan time.Duration) (*FileCleanResult, error) {
	result := &FileCleanResult{}
	cutoff := time.Now().Add(-olderThan)

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if info.ModTime().Before(cutoff) {
			entry := FileEntry{
				Path:     path,
				Size:     info.Size(),
				Modified: info.ModTime().Format(time.RFC3339),
			}
			result.OldFiles = append(result.OldFiles, entry)
			result.TotalSize += info.Size()
			result.TotalCount++
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

// VirtualMemoryResult is the result of a virtual memory scan.
type VirtualMemoryResult struct {
	PageFile     string `json:"pagefile"`
	PageFileSize int64  `json:"pagefile_size"`
	HiberFile    string `json:"hiberfile"`
	HiberFileSize int64 `json:"hiberfile_size"`
	SwapFile     string `json:"swapfile"`
	SwapFileSize int64  `json:"swapfile_size"`
	TotalSize    int64  `json:"total_size"`
}

// ScanVirtualMemory scans for pagefile.sys, hiberfil.sys, swapfile.sys.
func ScanVirtualMemory() (*VirtualMemoryResult, error) {
	result := &VirtualMemoryResult{}

	// pagefile.sys
	if info, err := os.Stat("C:\\pagefile.sys"); err == nil {
		result.PageFile = "C:\\pagefile.sys"
		result.PageFileSize = info.Size()
	}

	// hiberfil.sys
	if info, err := os.Stat("C:\\hiberfil.sys"); err == nil {
		result.HiberFile = "C:\\hiberfil.sys"
		result.HiberFileSize = info.Size()
	}

	// swapfile.sys
	if info, err := os.Stat("C:\\swapfile.sys"); err == nil {
		result.SwapFile = "C:\\swapfile.sys"
		result.SwapFileSize = info.Size()
	}

	result.TotalSize = result.PageFileSize + result.HiberFileSize + result.SwapFileSize

	return result, nil
}