package clean

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// AuditEntry is one audit log entry.
type AuditEntry struct {
	Time     string `json:"time"`
	Action   string `json:"action"`
	Scenario string `json:"scenario"`
	Category string `json:"category"`
	Path     string `json:"path"`
	Size     int64  `json:"size"`
	Result   string `json:"result"`
	Error    string `json:"error,omitempty"`
}

// AuditLog writes audit entries to a log file.
type AuditLog struct {
	path string
}

// NewAuditLog creates a new audit log.
func NewAuditLog() *AuditLog {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".disk-cleaner")
	os.MkdirAll(dir, 0755)
	return &AuditLog{path: filepath.Join(dir, "audit.log")}
}

// Log writes one entry.
func (a *AuditLog) Log(entry AuditEntry) {
	entry.Time = time.Now().Format(time.RFC3339)
	f, err := os.OpenFile(a.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	data, _ := json.Marshal(entry)
	f.Write(data)
	f.Write([]byte("\n"))
}

// LogAction logs a clean action result.
func (a *AuditLog) LogAction(ar ActionResult, dryRun bool) {
	a.Log(AuditEntry{
		Action:   ar.Action,
		Scenario: ar.Scenario,
		Category: ar.Category,
		Size:     ar.BytesFreed + ar.BytesMoved,
		Result:   "ok",
		Error:    ar.Error,
	})
	if dryRun {
		a.Log(AuditEntry{
			Action:   ar.Action,
			Scenario: ar.Scenario,
			Category: ar.Category,
			Size:     ar.BytesFreed + ar.BytesMoved,
			Result:   "dry_run",
		})
	}
}