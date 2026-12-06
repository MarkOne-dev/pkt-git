package cli

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/MarkOne-dev/pkt-git/internal/snapshot"
)

// resolveSingleTopology returns explicitPath if non-empty, or auto-detects a
// single .pkt/.pka file in the current repository.
func resolveSingleTopology(cmdName, explicitPath string) (string, error) {
	if explicitPath != "" {
		return explicitPath, nil
	}
	topos, err := snapshot.FindTopologies(".")
	if err != nil {
		return "", err
	}
	if len(topos) == 0 {
		return "", usagef("%s: no .pkt or .pka files found in repository; specify a file path", cmdName)
	}
	if len(topos) > 1 {
		return "", usagef("%s: multiple topologies found (%s); specify one", cmdName, strings.Join(topos, ", "))
	}
	return topos[0], nil
}

// resolveSingleSnapshot returns explicitPath if non-empty, or auto-detects a
// single base.snapshot.xml under snapshot/.
func resolveSingleSnapshot(cmdName, explicitPath string) (string, error) {
	if explicitPath != "" {
		return explicitPath, nil
	}
	snaps, err := snapshot.FindSnapshots(".")
	if err != nil {
		return "", err
	}
	if len(snaps) == 0 {
		return "", usagef("%s: no snapshots found under snapshot/; run 'pkt export' first or specify a path", cmdName)
	}
	if len(snaps) > 1 {
		return "", usagef("%s: multiple snapshots found (%s); specify one", cmdName, strings.Join(snaps, ", "))
	}
	return snaps[0], nil
}

// resolveBuildTargets resolves (snapshotPath, outputPktPath) from 0, 1, or 2 CLI args.
func resolveBuildTargets(args []string) (string, string, error) {
	switch len(args) {
	case 2:
		return args[0], args[1], nil
	case 1:
		snap := normalizeSnapshotXMLPath(args[0])
		return snap, inferOutputBinary(snap), nil
	default:
		snap, err := resolveSingleSnapshot("build", "")
		if err != nil {
			return "", "", err
		}
		return snap, inferOutputBinary(snap), nil
	}
}

func normalizeSnapshotXMLPath(p string) string {
	info, err := os.Stat(p)
	if err == nil && info.IsDir() {
		return filepath.ToSlash(filepath.Join(p, "base.snapshot.xml"))
	}
	return p
}

func inferOutputBinary(snapPath string) string {
	candidate := snapshot.DefaultBinaryPath(snapPath)
	pkaCandidate := strings.TrimSuffix(candidate, ".pkt") + ".pka"
	if _, err := os.Stat(pkaCandidate); err == nil {
		return pkaCandidate
	}
	return candidate
}
