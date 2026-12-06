package hooks

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MarkOne-dev/pkt-git/internal/snapshot"
)

func TestPrepareCommitMsgAddsNetworkSummary(t *testing.T) {
	dir := initRepo(t)
	if _, err := Init(dir, "/opt/pkt"); err != nil {
		t.Fatalf("Init: %v", err)
	}

	pktRel := filepath.Join("topologia", "lab.pkt")
	pktPath := filepath.Join(dir, pktRel)
	writeFile(t, dir, pktRel, encodeBinary(t, minimalXML))
	if _, err := snapshot.Export(pktPath, filepath.Join(dir, "snapshot", "lab")); err != nil {
		t.Fatalf("Export: %v", err)
	}
	runGit(t, dir, "add", ".")

	msgFile := filepath.Join(dir, ".git", "COMMIT_EDITMSG")
	if err := os.WriteFile(msgFile, []byte("\n# Please enter the commit message\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := PrepareCommitMsg(dir, msgFile, ""); err != nil {
		t.Fatalf("PrepareCommitMsg: %v", err)
	}

	got, err := os.ReadFile(msgFile)
	if err != nil {
		t.Fatal(err)
	}
	text := string(got)
	if !strings.Contains(text, "# pkt-git detected network changes:") || !strings.Contains(text, "lab: add R1") {
		t.Fatalf("unexpected COMMIT_EDITMSG:\n%s", text)
	}
}

func TestPrepareCommitMsgSkipsNonEmptySource(t *testing.T) {
	dir := initRepo(t)
	msgFile := filepath.Join(dir, "MSG")
	orig := "explicit message\n"
	if err := os.WriteFile(msgFile, []byte(orig), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := PrepareCommitMsg(dir, msgFile, "message"); err != nil {
		t.Fatalf("PrepareCommitMsg: %v", err)
	}
	got, err := os.ReadFile(msgFile)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != orig {
		t.Fatalf("msg modified when source=message: %q", string(got))
	}
}
