package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDiffCommandAgainstHead(t *testing.T) {
	dir := initCLIRepo(t)
	t.Chdir(dir)

	pktPath := filepath.Join(dir, "topologia", "lab.pkt")
	writeCLIFile(t, pktPath, encodeCLI(t, minimalCLIXML))

	if code, _, stderr := runCLI("export"); code != 0 {
		t.Fatalf("export failed: %s", stderr)
	}
	runGitCLI(t, dir, "add", ".")
	runGitCLI(t, dir, "commit", "-m", "initial topology")

	// Modify R1 config via pkt edit.
	if code, _, stderr := runCLI("edit", "insertafter", "snapshot/lab/base.snapshot.xml", "R1", "hostname R1", "ip route 10.0.0.0 255.0.0.0 192.168.1.1"); code != 0 {
		t.Fatalf("edit failed: %s", stderr)
	}

	code, stdout, stderr := runCLI("diff")
	if code != 0 {
		t.Fatalf("diff failed: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "Device Configuration Changes:") || !strings.Contains(stdout, "+ ip route 10.0.0.0 255.0.0.0 192.168.1.1") {
		t.Fatalf("unexpected diff output:\n%s", stdout)
	}

	code, stdout, stderr = runCLI("diff", "--topology")
	if code != 0 {
		t.Fatalf("diff --topology failed: code=%d stderr=%q", code, stderr)
	}
	if strings.Contains(stdout, "Device Configuration Changes:") {
		t.Fatalf("--topology should not show config changes:\n%s", stdout)
	}
}
