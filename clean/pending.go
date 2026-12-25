package clean

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// PendingEntry is a file that couldn't be deleted.
type PendingEntry struct {
	Path     string `json:"path"`
	Reason   string `json:"reason"`
	Time     string `json:"time"`
	Retries  int    `json:"retries"`
}

// PendingStore manages the pending file list.
type PendingStore struct {
	path string
}

// NewPendingStore creates or loads the pending store.
func NewPendingStore() *PendingStore {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".disk-cleaner")
	os.MkdirAll(dir, 0755)
	return &PendingStore{path: filepath.Join(dir, "pending.json")}
}

// Add adds skipped files to the pending list.
func (p *PendingStore) Add(paths []string, reason string) {
	var entries []PendingEntry
	data, err := os.ReadFile(p.path)
	if err == nil {
		json.Unmarshal(data, &entries)
	}

	now := time.Now().Format(time.RFC3339)
	for _, path := range paths {
		found := false
		for i, e := range entries {
			if e.Path == path {
				entries[i].Retries++
				entries[i].Time = now
				entries[i].Reason = reason
				found = true
				break
			}
		}
		if !found {
			entries = append(entries, PendingEntry{Path: path, Reason: reason, Time: now, Retries: 1})
		}
	}

	out, _ := json.MarshalIndent(entries, "", "  ")
	os.WriteFile(p.path, out, 0644)
}

// Get returns all pending entries.
func (p *PendingStore) Get() []PendingEntry {
	var entries []PendingEntry
	data, err := os.ReadFile(p.path)
	if err != nil {
		return nil
	}
	json.Unmarshal(data, &entries)
	return entries
}

// Clear removes all pending entries.
func (p *PendingStore) Clear() {
	os.Remove(p.path)
}

// ClearPath removes a specific path from pending.
func (p *PendingStore) ClearPath(path string) {
	var entries []PendingEntry
	data, err := os.ReadFile(p.path)
	if err != nil {
		return
	}
	json.Unmarshal(data, &entries)
	var out []PendingEntry
	for _, e := range entries {
		if e.Path != path {
			out = append(out, e)
		}
	}
	data, _ = json.MarshalIndent(out, "", "  ")
	os.WriteFile(p.path, data, 0644)
}