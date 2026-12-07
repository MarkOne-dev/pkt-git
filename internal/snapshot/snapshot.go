// Package snapshot owns the filesystem contract for textual Packet Tracer
// snapshots: export, build, sync, and inspect.
package snapshot

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MarkOne-dev/pkt-git/internal/codec"
	"github.com/MarkOne-dev/pkt-git/internal/fsx"
	"github.com/MarkOne-dev/pkt-git/internal/topology"
)

// ExportResult summarizes a completed export.
type ExportResult struct {
	XMLSize       int
	ConfigCount   int
	HostCount     int
	ServiceCount  int
	WirelessCount int
	IoTCount      int
	ScriptCount   int
	DeviceCount   int
	LinkCount     int
	// Files lists generated paths relative to the output directory, using
	// forward slashes. Removed lists stale config/host/service/wireless/iot files that were deleted.
	Files   []string
	Removed []string
}

type exportFiles struct {
	xml      []byte
	configs  map[string][]byte
	hosts    map[string][]byte
	services map[string][]byte
	wireless map[string][]byte
	iot      map[string][]byte
	scripts  map[string][]byte
	metadata []byte
	devices  int
	links    int
}

// Export decodes a binary, parses it, computes every output in memory, and
// only then refreshes the snapshot directory. Decode and parse failures leave
// the previous snapshot untouched.
func Export(pktPath, outputDir string) (ExportResult, error) {
	raw, err := os.ReadFile(pktPath)
	if err != nil {
		return ExportResult{}, fmt.Errorf("snapshot: read %s: %w", pktPath, err)
	}

	files, err := prepareExport(filepath.Base(pktPath), raw)
	if err != nil {
		return ExportResult{}, fmt.Errorf("snapshot: export %s: %w", pktPath, err)
	}

	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return ExportResult{}, fmt.Errorf("snapshot: create %s: %w", outputDir, err)
	}
	if err := fsx.WriteFileAtomic(filepath.Join(outputDir, "base.snapshot.xml"), files.xml, 0o644); err != nil {
		return ExportResult{}, err
	}

	derived, removed, err := writeDerivedSnapshotFiles(outputDir, files)
	if err != nil {
		return ExportResult{}, err
	}

	generated := make([]string, 0, 1+len(derived)+len(removed))
	generated = append(generated, "base.snapshot.xml")
	generated = append(generated, derived...)
	for _, name := range removed {
		if strings.Contains(name, "/") {
			generated = append(generated, name)
		} else {
			generated = append(generated, path.Join("configs", name))
		}
	}

	return ExportResult{
		XMLSize:       len(files.xml),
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

func prepareExport(sourceFile string, raw []byte) (exportFiles, error) {
	xmlData, err := codec.Decode(raw)
	if err != nil {
		return exportFiles{}, err
	}
	return prepareSnapshot(sourceFile, xmlData)
}

func prepareSnapshot(sourceFile string, xmlData []byte) (exportFiles, error) {
	doc, err := topology.Parse(xmlData)
	if err != nil {
		return exportFiles{}, err
	}
	if err := topology.ValidateUniqueConfigNames(doc.Devices); err != nil {
		return exportFiles{}, err
	}

	configs := make(map[string][]byte)
	hosts := make(map[string][]byte)
	services := make(map[string][]byte)
	wireless := make(map[string][]byte)
	iot := make(map[string][]byte)
	scripts := make(map[string][]byte)
	for _, device := range doc.Devices {
		if len(device.RunningConfig) > 0 {
			configs[topology.ConfigFileName(device)] = []byte(strings.Join(device.RunningConfig, "\n") + "\n")
		}
		if device.HostConfig != nil {
			hostJSON, err := device.HostConfig.JSON()
			if err != nil {
				return exportFiles{}, err
			}
			hosts[topology.HostFileName(device)] = hostJSON
		}
		if device.ServerServices != nil {
			svcJSON, err := device.ServerServices.JSON()
			if err != nil {
				return exportFiles{}, err
			}
			services[topology.ServiceFileName(device)] = svcJSON
		}
		if device.WirelessConfig != nil {
			wJSON, err := device.WirelessConfig.JSON()
			if err != nil {
				return exportFiles{}, err
			}
			wireless[topology.WirelessFileName(device)] = wJSON
		}
		if device.IoTConfig != nil {
			iotJSON, err := device.IoTConfig.JSON()
			if err != nil {
				return exportFiles{}, err
			}
			iot[topology.IoTFileName(device)] = iotJSON
			for _, sc := range device.IoTConfig.Scripts {
				if sc.Content != "" {
					scripts[topology.ScriptFileName(device, sc.Name)] = []byte(sc.Content)
				}
			}
		}
	}

	metadata, err := topology.CatalogFor(sourceFile, doc).JSON()
	if err != nil {
		return exportFiles{}, err
	}

	return exportFiles{
		xml:      xmlData,
		configs:  configs,
		hosts:    hosts,
		services: services,
		wireless: wireless,
		iot:      iot,
		scripts:  scripts,
		metadata: metadata,
		devices:  len(doc.Devices),
		links:    len(doc.Links),
	}, nil
}

func writeDerivedSnapshotFiles(projectDir string, files exportFiles) (generated []string, removed []string, err error) {
	sections := []struct {
		dirName string
		ext     string
		items   map[string][]byte
		always  bool
	}{
		{dirName: "configs", ext: ".cfg", items: files.configs, always: true},
		{dirName: "hosts", ext: ".json", items: files.hosts, always: false},
		{dirName: "services", ext: ".json", items: files.services, always: false},
		{dirName: "wireless", ext: ".json", items: files.wireless, always: false},
		{dirName: "iot", ext: ".json", items: files.iot, always: false},
		{dirName: "scripts", ext: "", items: files.scripts, always: false},
	}

	for _, sec := range sections {
		dirPath := filepath.Join(projectDir, sec.dirName)
		if len(sec.items) > 0 || sec.always {
			if mkErr := os.MkdirAll(dirPath, 0o755); mkErr != nil {
				return nil, nil, fmt.Errorf("snapshot: create %s: %w", dirPath, mkErr)
			}
		}
		names := make([]string, 0, len(sec.items))
		for name := range sec.items {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			if wErr := fsx.WriteFileAtomic(filepath.Join(dirPath, name), sec.items[name], 0o644); wErr != nil {
				return nil, nil, wErr
			}
			generated = append(generated, path.Join(sec.dirName, name))
		}
		pruned, pErr := pruneDirFiles(dirPath, sec.items, sec.ext)
		if pErr != nil {
			return nil, nil, pErr
		}
		for _, name := range pruned {
			if sec.dirName == "configs" {
				removed = append(removed, name)
			} else {
				removed = append(removed, path.Join(sec.dirName, name))
			}
		}
	}

	metadataDir := filepath.Join(projectDir, "metadata")
	if mkErr := os.MkdirAll(metadataDir, 0o755); mkErr != nil {
		return nil, nil, fmt.Errorf("snapshot: create %s: %w", metadataDir, mkErr)
	}
	if wErr := fsx.WriteFileAtomic(filepath.Join(metadataDir, "topology.json"), files.metadata, 0o644); wErr != nil {
		return nil, nil, wErr
	}
	generated = append(generated, path.Join("metadata", "topology.json"))

	return generated, removed, nil
}

// DefaultSnapshotDir returns the conventional snapshot directory for a .pkt file:
// "snapshot/<stem>", using canonical forward slashes on all platforms.
func DefaultSnapshotDir(pktPath string) string {
	cleaned := strings.ReplaceAll(pktPath, "\\", "/")
	base := path.Base(cleaned)
	ext := path.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	return path.Join("snapshot", stem)
}

// FindTopologies searches root for .pkt and .pka files, skipping ignored directories
// such as .git, .githooks, snapshot, bin, dist, node_modules, and skills.
// It returns sorted, canonical forward-slash relative paths to discovered topology files.
func FindTopologies(root string) ([]string, error) {
	if root == "" {
		root = "."
	}
	var topologies []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if strings.HasPrefix(name, ".") || name == "snapshot" || name == "bin" || name == "dist" || name == "node_modules" || name == "skills" {
				if p != root {
					return filepath.SkipDir
				}
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		if ext == ".pkt" || ext == ".pka" {
			if strings.HasSuffix(d.Name(), ".rebuilt.pkt") {
				return nil
			}
			rel, relErr := filepath.Rel(root, p)
			if relErr != nil {
				topologies = append(topologies, filepath.ToSlash(filepath.Clean(p)))
			} else {
				topologies = append(topologies, filepath.ToSlash(filepath.Clean(rel)))
			}
		}
		return nil
	})
	sort.Strings(topologies)
	return topologies, err
}

// FindSnapshots searches root/snapshot for base.snapshot.xml files and returns
// sorted, canonical forward-slash relative paths.
func FindSnapshots(root string) ([]string, error) {
	if root == "" {
		root = "."
	}
	snapRoot := filepath.Join(root, "snapshot")
	info, err := os.Stat(snapRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	if !info.IsDir() {
		return nil, nil
	}
	var snapshots []string
	err = filepath.WalkDir(snapRoot, func(p string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() && d.Name() == "base.snapshot.xml" {
			rel, relErr := filepath.Rel(root, p)
			if relErr != nil {
				snapshots = append(snapshots, filepath.ToSlash(filepath.Clean(p)))
			} else {
				snapshots = append(snapshots, filepath.ToSlash(filepath.Clean(rel)))
			}
		}
		return nil
	})
	sort.Strings(snapshots)
	return snapshots, err
}

// DefaultBinaryPath derives the conventional topologia/<project>.pkt output path
// from a snapshot directory or base.snapshot.xml path.
func DefaultBinaryPath(snapshotPath string) string {
	cleaned := strings.ReplaceAll(snapshotPath, "\\", "/")
	cleaned = strings.TrimSuffix(cleaned, "/")
	if path.Base(cleaned) == "base.snapshot.xml" {
		cleaned = path.Dir(cleaned)
	}
	stem := path.Base(cleaned)
	if stem == "." || stem == "" || stem == "snapshot" {
		stem = "topology"
	}
	return path.Join("topologia", stem+".pkt")
}
