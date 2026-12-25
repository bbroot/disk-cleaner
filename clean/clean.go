package clean

import (
	"crypto/sha256"
	"disk-cleaner/scan"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Action is one clean action.
type Action struct {
	Scenario string `json:"scenario"`
	Category string `json:"category"`
	Action   string `json:"action"` // "delete", "move", "copy", "dedupe", "preserve"
	Target   string `json:"target,omitempty"`
	Keep     string `json:"keep,omitempty"` // "first", "newest", "longest_path"
}

// Result is the clean result.
type Result struct {
	DryRun    bool           `json:"dry_run"`
	Actions   []ActionResult `json:"actions"`
	TotalFreed int64        `json:"total_freed"`
	TotalMoved int64        `json:"total_moved"`
	Errors    []string       `json:"errors,omitempty"`
	Warning   string         `json:"warning,omitempty"`
}

// ActionResult is the result of one action.
type ActionResult struct {
	Scenario   string   `json:"scenario"`
	Category   string   `json:"category"`
	Action     string   `json:"action"`
	FilesDone  int      `json:"files_done"`
	BytesFreed int64    `json:"bytes_freed"`
	BytesMoved int64    `json:"bytes_moved"`
	Skipped    []string `json:"skipped,omitempty"`
	Error      string   `json:"error,omitempty"`
}

// Run executes the clean actions.
func Run(actions []Action, dryRun bool, yes bool) (*Result, error) {
	result := &Result{DryRun: dryRun}
	audit := NewAuditLog()

	for _, a := range actions {
		ar := executeAction(a, dryRun)
		result.Actions = append(result.Actions, ar)
		result.TotalFreed += ar.BytesFreed
		result.TotalMoved += ar.BytesMoved
		if ar.Error != "" {
			result.Errors = append(result.Errors, fmt.Sprintf("%s/%s: %s", a.Scenario, a.Category, ar.Error))
		}
		audit.LogAction(ar, dryRun)
	}

	return result, nil
}

func executeAction(a Action, dryRun bool) ActionResult {
	ar := ActionResult{Scenario: a.Scenario, Category: a.Category, Action: a.Action}

	rules := scanRules()
	var matched []scan.Rule
	for _, r := range rules {
		if r.Scenario == a.Scenario && r.Category == a.Category {
			matched = append(matched, r)
		}
	}

	if len(matched) == 0 {
		ar.Error = "no matching rule"
		return ar
	}

	for _, r := range matched {
		// check admin requirement
		if r.Admin && !IsAdmin() {
			ar.Error = "requires admin privileges"
			return ar
		}
		expanded := expandPath(r.Path)
		matches, err := filepath.Glob(expanded)
		if err != nil {
			ar.Error = err.Error()
			return ar
		}

		for _, m := range matches {
			info, err := os.Stat(m)
			if err != nil {
				continue
			}
			if info.IsDir() {
				processDir(&ar, m, a, dryRun)
			} else {
				processFile(&ar, m, a, dryRun)
			}
		}
	}

	return ar
}

func processDir(ar *ActionResult, dir string, a Action, dryRun bool) {
	// for dedupe, handle the whole directory at once
	if a.Action == "dedupe" {
		processDedupeDir(ar, dir, dryRun)
		return
	}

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
			processDir(ar, full, a, dryRun)
		} else {
			processFile(ar, full, a, dryRun)
		}
	}
}

func processDedupeDir(ar *ActionResult, dir string, dryRun bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	// group by size first
	bySize := make(map[int64][]string)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		full := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			continue
		}
		bySize[info.Size()] = append(bySize[info.Size()], full)
	}
	// for groups with >1 file, hash and group by hash
	for _, group := range bySize {
		if len(group) < 2 {
			continue
		}
		byHash := make(map[string][]string)
		for _, f := range group {
			h, err := hashFile(f)
			if err != nil {
				continue
			}
			byHash[h] = append(byHash[h], f)
		}
		for _, dupGroup := range byHash {
			if len(dupGroup) < 2 {
				continue
			}
			// keep first, delete rest
			for i := 1; i < len(dupGroup); i++ {
				f := dupGroup[i]
				info, err := os.Stat(f)
				if err != nil {
					continue
				}
				if !dryRun {
					if err := os.Remove(f); err != nil {
						ar.Error = err.Error()
						return
					}
				}
				ar.FilesDone++
				ar.BytesFreed += info.Size()
			}
		}
	}
}

func processFile(ar *ActionResult, path string, a Action, dryRun bool) {
	info, err := os.Stat(path)
	if err != nil {
		return
	}

	switch a.Action {
	case "delete", "delete_dir":
		if !dryRun {
			// try recycle bin first, fallback to permanent delete
			if err := MoveToRecycleBin(path); err != nil {
				if err := os.Remove(path); err != nil {
					// tmp files locked by other software — skip silently
					lower := strings.ToLower(path)
					if strings.Contains(lower, "tmp") || strings.Contains(lower, "\\temp\\") || strings.Contains(lower, "/temp/") {
						return
					}
					// other locked files — report
					ar.Skipped = append(ar.Skipped, path)
					return
				}
			}
		}
		ar.FilesDone++
		ar.BytesFreed += info.Size()

	case "move":
		if a.Target == "" {
			ar.Error = "move requires target"
			return
		}
		// check target disk space
		if err := CheckDiskSpace(a.Target, info.Size()); err != nil {
			ar.Error = err.Error()
			return
		}
		target := filepath.Join(a.Target, filepath.Base(path))
		if !dryRun {
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				ar.Error = err.Error()
				return
			}
			// try rename first (atomic, same device)
			if err := os.Rename(path, target); err != nil {
				// fallback to copy+delete for cross-device
				if err := copyFile(path, target); err != nil {
					ar.Error = err.Error()
					return
				}
				// verify copy before deleting source
				if err := VerifyMove(path, target); err != nil {
					ar.Error = fmt.Sprintf("move verification failed: %v", err)
					os.Remove(target)
					return
				}
				if err := os.Remove(path); err != nil {
					ar.Error = err.Error()
					return
				}
			}
			// rename succeeded, no verification needed (atomic)
		}
		ar.FilesDone++
		ar.BytesMoved += info.Size()

	case "copy":
		if a.Target == "" {
			ar.Error = "copy requires target"
			return
		}
		// check target disk space
		if err := CheckDiskSpace(a.Target, info.Size()); err != nil {
			ar.Error = err.Error()
			return
		}
		target := filepath.Join(a.Target, filepath.Base(path))
		if !dryRun {
			if err := copyFile(path, target); err != nil {
				ar.Error = err.Error()
				return
			}
		}
		ar.FilesDone++
		ar.BytesMoved += info.Size()

	case "preserve":
		// do nothing
	}
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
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

func scanRules() []scan.Rule {
	return scan.Rules
}

// MarshalJSON for pretty output.
func (r *Result) MarshalJSON() ([]byte, error) {
	type Alias Result
	return json.Marshal((*Alias)(r))
}

func init() {
	_ = time.Now
}