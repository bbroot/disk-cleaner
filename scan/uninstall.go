package scan

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// UninstallRemnant is a folder that looks like an uninstall remnant.
type UninstallRemnant struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	Modified   string `json:"modified"`
	HasRegistry bool  `json:"has_registry"`
}

// RegistryEntry is a registry key to clean.
type RegistryEntry struct {
	Key   string `json:"key"`
	Value string `json:"value,omitempty"`
	Type  string `json:"type"`
}

// ScanUninstallRemnants scans for folders that look like uninstall remnants.
func ScanUninstallRemnants() ([]UninstallRemnant, error) {
	var remnants []UninstallRemnant

	dirs := []string{
		filepath.Join(os.Getenv("ProgramFiles")),
		filepath.Join(os.Getenv("ProgramFiles(x86)")),
		filepath.Join(os.Getenv("LOCALAPPDATA")),
		filepath.Join(os.Getenv("APPDATA")),
		filepath.Join(os.Getenv("ProgramData")),
	}

	// get list of installed programs from registry
	installed := getInstalledPrograms()

	for _, dir := range dirs {
		if dir == "" {
			continue
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			// skip known system folders
			if isSystemFolder(name) {
				continue
			}
			full := filepath.Join(dir, name)
			info, err := e.Info()
			if err != nil {
				continue
			}
			// check if this folder has a registry entry
			hasReg := false
			for _, prog := range installed {
				if strings.EqualFold(prog, name) {
					hasReg = true
					break
				}
			}
			if !hasReg {
				remnants = append(remnants, UninstallRemnant{
					Path:        full,
					Name:        name,
					Size:        info.Size(),
					Modified:    info.ModTime().String(),
					HasRegistry: false,
				})
			}
		}
	}

	return remnants, nil
}

func isSystemFolder(name string) bool {
	systemFolders := map[string]bool{
		"Microsoft":     true,
		"Windows":       true,
		"WindowsApps":   true,
		"Common Files":  true,
		"Internet Explorer": true,
		"ModifiableWindowsApps": true,
		"Package Cache": true,
		"Temp":          true,
		"TempLow":       true,
	}
	return systemFolders[name]
}

func getInstalledPrograms() []string {
	var programs []string

	// query HKLM uninstall keys
	cmd := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`, "/s")
	out, err := cmd.Output()
	if err == nil {
		programs = append(programs, parseRegistryOutput(string(out))...)
	}

	// query HKCU uninstall keys
	cmd = exec.Command("reg", "query", `HKCU\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall`, "/s")
	out, err = cmd.Output()
	if err == nil {
		programs = append(programs, parseRegistryOutput(string(out))...)
	}

	return programs
}

func parseRegistryOutput(out string) []string {
	var names []string
	lines := strings.Split(out, "\n")
	for _, line := range lines {
		if strings.Contains(line, "DisplayName") {
			parts := strings.Split(line, "REG_")
			if len(parts) > 1 {
				name := strings.TrimSpace(parts[1])
				if name != "" {
					names = append(names, name)
				}
			}
		}
	}
	return names
}

// ScanRegistry scans for useless registry entries.
func ScanRegistry() ([]RegistryEntry, error) {
	var entries []RegistryEntry

	// MRU keys
	mruKeys := []string{
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\RunMRU`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\StreamMRU`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\TrayNotify`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\WordWheelQuery`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\ComDlg32\LastVisitedPidlMRU`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\ComDlg32\OpenSavePidlMRU`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\ComDlg32\PidlMRU`,
		`HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\MenuOrder`,
	}

	for _, key := range mruKeys {
		cmd := exec.Command("reg", "query", key)
		if err := cmd.Run(); err == nil {
			entries = append(entries, RegistryEntry{
				Key:  key,
				Type: "MRU",
			})
		}
	}

	// Office recent files
	officeKeys := []string{
		`HKCU\Software\Microsoft\Office\16.0\Word\Recent Files`,
		`HKCU\Software\Microsoft\Office\16.0\Excel\Recent Files`,
		`HKCU\Software\Microsoft\Office\16.0\PowerPoint\Recent Files`,
	}

	for _, key := range officeKeys {
		cmd := exec.Command("reg", "query", key)
		if err := cmd.Run(); err == nil {
			entries = append(entries, RegistryEntry{
				Key:  key,
				Type: "Recent",
			})
		}
	}

	return entries, nil
}

// CleanRegistry deletes a registry key.
func CleanRegistry(key string) error {
	cmd := exec.Command("reg", "delete", key, "/f")
	return cmd.Run()
}