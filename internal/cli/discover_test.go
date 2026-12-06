package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestZeroArgAutoDetection(t *testing.T) {
	dir := initCLIRepo(t)
	t.Chdir(dir)

	pktPath := filepath.Join(dir, "topologia", "lab.pkt")
	writeCLIFile(t, pktPath, encodeCLI(t, minimalCLIXML))

	// export with 0 args
	code, stdout, stderr := runCLI("export")
	if code != 0 {
		t.Fatalf("export: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "exported topologia/lab.pkt -> snapshot/lab") {
		t.Fatalf("export stdout = %q", stdout)
	}

	// inspect with 0 args
	code, stdout, stderr = runCLI("inspect")
	if code != 0 {
		t.Fatalf("inspect: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "R1") {
		t.Fatalf("inspect stdout = %q", stdout)
	}

	// verify with 0 args
	code, stdout, stderr = runCLI("verify")
	if code != 0 {
		t.Fatalf("verify: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "verified") {
		t.Fatalf("verify stdout = %q", stdout)
	}

	// sync with 0 args
	code, stdout, stderr = runCLI("sync")
	if code != 0 {
		t.Fatalf("sync: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "refreshed snapshot/lab/base.snapshot.xml") {
		t.Fatalf("sync stdout = %q", stdout)
	}

	// build with 0 args (remove binary first to prove it is rebuilt)
	if err := os.Remove(pktPath); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = runCLI("build")
	if code != 0 {
		t.Fatalf("build: code=%d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "built topologia/lab.pkt") {
		t.Fatalf("build stdout = %q", stdout)
	}
	if _, err := os.Stat(pktPath); err != nil {
		t.Fatalf("rebuilt binary missing: %v", err)
	}
}
