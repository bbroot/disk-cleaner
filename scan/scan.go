package scan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CategoryResult is the scan result for one category.
type CategoryResult struct {
	Name        string       `json:"name"`
	Path        string       `json:"path"`
	FileCount   int          `json:"file_count"`
	TotalSize   int64        `json:"total_size"`
	Duplicates  []DupGroup   `json:"duplicates,omitempty"`
	Files       []FileEntry  `json:"files,omitempty"`
	Error       string       `json:"error,omitempty"`
}

// FileEntry is one file.
type FileEntry struct {
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Modified string `json:"modified"`
}

// DupGroup is a group of duplicate files.
type DupGroup struct {
	Hash  string      `json:"hash"`
	Size  int64       `json:"size"`
	Files []string    `json:"files"`
}

// ScenarioResult is the scan result for one scenario.
type ScenarioResult struct {
	Name       string           `json:"name"`
	Categories []CategoryResult `json:"categories"`
}

// Report is the full scan report.
type Report struct {
	Version    string           `json:"version"`
	ScannedAt  string           `json:"scanned_at"`
	Scenarios  []ScenarioResult `json:"scenarios"`
	TotalFiles int              `json:"total_files"`
	TotalSize  int64            `json:"total_size"`
	Advice     string           `json:"advice"`
}

// Run scans all rules (or one scenario) and returns a report.
func Run(scenario string) (*Report, error) {
	rules := FilterRules(scenario)
	byScenario := make(map[string][]Rule)
	var scenarioOrder []string
	for _, r := range rules {
		if _, ok := byScenario[r.Scenario]; !ok {
			scenarioOrder = append(scenarioOrder, r.Scenario)
		}
		byScenario[r.Scenario] = append(byScenario[r.Scenario], r)
	}

	report := &Report{
		Version:   "0.1.0",
		ScannedAt: time.Now().Format(time.RFC3339),
		Advice:    "数据无价。照片/文档建议用 move 转移到其他磁盘，而非直接删除。缓存/日志可直接删除。",
	}

	for _, sc := range scenarioOrder {
		sr := ScenarioResult{Name: sc}
		for _, r := range byScenario[sc] {
			cr := scanRule(r)
			sr.Categories = append(sr.Categories, cr)
			report.TotalFiles += cr.FileCount
			report.TotalSize += cr.TotalSize
		}
		report.Scenarios = append(report.Scenarios, sr)
	}

	return report, nil
}

func scanRule(r Rule) CategoryResult {
	cr := CategoryResult{Name: r.Category, Path: r.Path}

	expanded := expandPath(r.Path)
	matches, err := filepath.Glob(expanded)
	if err != nil {
		cr.Error = err.Error()
		return cr
	}

	for _, m := range matches {
		info, err := os.Stat(m)
		if err != nil {
			continue
		}
		if info.IsDir() {
			scanDir(&cr, m, r)
		} else {
			cr.FileCount++
			cr.TotalSize += info.Size()
			cr.Files = append(cr.Files, FileEntry{
				Path:     m,
				Size:     info.Size(),
				Modified: info.ModTime().Format(time.RFC3339),
			})
		}
	}

	if r.Action == "dedupe" && cr.FileCount > 0 {
		cr.Duplicates = findDuplicates(cr.Files)
	}

	return cr
}

func scanDir(cr *CategoryResult, dir string, r Rule) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		full := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		if info.IsDir() {
			scanDir(cr, full, r)
		} else {
			if r.OlderDays > 0 && time.Since(info.ModTime()) < time.Duration(r.OlderDays)*24*time.Hour {
				continue
			}
			if len(r.Extensions) > 0 {
				ext := strings.ToLower(filepath.Ext(e.Name()))
				found := false
				for _, ex := range r.Extensions {
					if ext == strings.ToLower(ex) {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}
			cr.FileCount++
			cr.TotalSize += info.Size()
			cr.Files = append(cr.Files, FileEntry{
				Path:     full,
				Size:     info.Size(),
				Modified: info.ModTime().Format(time.RFC3339),
			})
		}
	}
}

func findDuplicates(files []FileEntry) []DupGroup {
	bySize := make(map[int64][]FileEntry)
	for _, f := range files {
		bySize[f.Size] = append(bySize[f.Size], f)
	}

	byHash := make(map[string][]FileEntry)
	for _, group := range bySize {
		if len(group) < 2 {
			continue
		}
		for _, f := range group {
			h, err := hashFile(f.Path)
			if err != nil {
				continue
			}
			byHash[h] = append(byHash[h], f)
		}
	}

	var dups []DupGroup
	for h, group := range byHash {
		if len(group) < 2 {
			continue
		}
		paths := make([]string, len(group))
		for i, f := range group {
			paths[i] = f.Path
		}
		dups = append(dups, DupGroup{Hash: h, Size: group[0].Size, Files: paths})
	}
	return dups
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func expandPath(p string) string {
	home, _ := os.UserHomeDir()
	replacements := map[string]string{
		"%USERPROFILE%":     home,
		"%APPDATA%":         filepath.Join(home, "AppData", "Roaming"),
		"%LOCALAPPDATA%":    filepath.Join(home, "AppData", "Local"),
		"%TEMP%":            filepath.Join(home, "AppData", "Local", "Temp"),
		"%ProgramData%":     "C:\\ProgramData",
		"%SystemRoot%":      "C:\\Windows",
	}
	for k, v := range replacements {
		p = strings.ReplaceAll(p, k, v)
	}
	// normalize backslashes to forward slashes for glob compatibility
	p = strings.ReplaceAll(p, "\\", "/")
	return p
}

// MarshalJSON for pretty output.
func (r *Report) MarshalJSON() ([]byte, error) {
	type Alias Report
	return json.Marshal((*Alias)(r))
}

func init() {
	// ensure expandPath works on Linux too (for testing)
	_ = fmt.Sprintf
}