package cli

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestStatusCommand(t *testing.T) {
	dir := initCLIRepo(t)
	t.Chdir(dir)

	pktPath := filepath.Join(dir, "topologia", "lab.pkt")
	writeCLIFile(t, pktPath, encodeCLI(t, minimalCLIXML))

	if code, _, stderr := runCLI("export"); code != 0 {
		t.Fatalf("export failed: %s", stderr)
	}
	runGitCLI(t, dir, "add", ".")
	runGitCLI(t, dir, "commit", "-m", "initial")

	code, stdout, stderr := runCLI("status")
	if code != 0 {
		t.Fatalf("status failed: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "in sync") || !strings.Contains(stdout, "clean (matches HEAD)") {
		t.Fatalf("unexpected status output:\n%s", stdout)
	}

	// Edit snapshot so it becomes out of sync with binary and dirty vs HEAD.
	if code, _, stderr := runCLI("edit", "insertafter", "snapshot/lab/base.snapshot.xml", "R1", "hostname R1", "ip route 10.0.0.0 255.0.0.0 192.168.1.1"); code != 0 {
		t.Fatalf("edit failed: %s", stderr)
	}

	code, stdout, stderr = runCLI("status")
	if code != 0 {
		t.Fatalf("status after edit failed: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "out of sync") || !strings.Contains(stdout, "update R1 (routing)") {
		t.Fatalf("unexpected status output after edit:\n%s", stdout)
	}
}
