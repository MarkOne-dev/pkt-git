package snapshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// SyncResult summarizes a completed derived-file refresh.
type SyncResult struct {
	XMLSize       int
	ConfigCount   int
	HostCount     int
	ServiceCount  int
	WirelessCount int
	IoTCount      int
	ScriptCount   int
	DeviceCount   int
	LinkCount     int
	// Files lists regenerated paths relative to the project directory, using
	// forward slashes. Removed lists stale generated files that were deleted.
	Files   []string
	Removed []string
}

// Sync regenerates configs/*.cfg, hosts/*.json, services/*.json, and
// metadata/topology.json from a snapshot XML, creating missing directories
// and pruning stale generated files. The XML itself is never written.
func Sync(snapshotPath string) (SyncResult, error) {
	xmlPath, err := resolveSnapshotXML(snapshotPath)
	if err != nil {
		return SyncResult{}, err
	}
	xmlData, err := os.ReadFile(xmlPath)
	if err != nil {
		return SyncResult{}, fmt.Errorf("snapshot: read %s: %w", xmlPath, err)
	}

	projectDir := filepath.Dir(xmlPath)
	files, err := prepareSnapshot(sourceFileFor(projectDir), xmlData)
	if err != nil {
		return SyncResult{}, fmt.Errorf("snapshot: sync %s: %w", xmlPath, err)
	}

	generated, removed, err := writeDerivedSnapshotFiles(projectDir, files)
	if err != nil {
		return SyncResult{}, err
	}

	return SyncResult{
		XMLSize:       len(xmlData),
		ConfigCount:   len(files.configs),
		HostCount:     len(files.hosts),
		ServiceCount:  len(files.services),
		WirelessCount: len(files.wireless),
		IoTCount:      len(files.iot),
		ScriptCount:   len(files.scripts),
		DeviceCount:   files.devices,
		LinkCount:     files.links,
		Files:         generated,
		Removed:       removed,
	}, nil
}

func resolveSnapshotXML(snapshotPath string) (string, error) {
	info, err := os.Stat(snapshotPath)
	if err != nil {
		return "", fmt.Errorf("snapshot: stat %s: %w", snapshotPath, err)
	}
	if info.IsDir() {
		return filepath.Join(snapshotPath, "base.snapshot.xml"), nil
	}
	return snapshotPath, nil
}

func sourceFileFor(projectDir string) string {
	metadataPath := filepath.Join(projectDir, "metadata", "topology.json")
	var existing struct {
		SourceFile string `json:"source_file"`
	}
	if data, err := os.ReadFile(metadataPath); err == nil {
		if json.Unmarshal(data, &existing) == nil && existing.SourceFile != "" {
			return existing.SourceFile
		}
	}

	name := filepath.Base(projectDir)
	if name == "." || name == string(filepath.Separator) || name == "" {
		name = "snapshot"
	}
	return name + ".pkt"
}

func pruneConfigs(configDir string, expected map[string][]byte) ([]string, error) {
	return pruneDirFiles(configDir, expected, ".cfg")
}

func pruneDirFiles(dir string, expected map[string][]byte, ext string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("snapshot: read %s: %w", dir, err)
	}

	expectedNames := make(map[string]string, len(expected))
	for name := range expected {
		expectedNames[strings.ToLower(name)] = name
	}

	removed := []string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ext) {
			continue
		}
		if _, ok := expected[entry.Name()]; ok {
			continue
		}
		// A case-only rename is a real stale file on a case-sensitive
		// filesystem, but the same file on a case-insensitive one. Keep it
		// only when both names resolve to the same inode.
		if expectedName, ok := expectedNames[strings.ToLower(entry.Name())]; ok {
			expectedInfo, expectedErr := os.Stat(filepath.Join(dir, expectedName))
			entryInfo, entryErr := entry.Info()
			if expectedErr == nil && entryErr == nil && os.SameFile(expectedInfo, entryInfo) {
				continue
			}
		}
		if err := os.Remove(filepath.Join(dir, entry.Name())); err != nil {
			return nil, fmt.Errorf("snapshot: remove stale file %s: %w", entry.Name(), err)
		}
		removed = append(removed, entry.Name())
	}
	sort.Strings(removed)
	return removed, nil
}
