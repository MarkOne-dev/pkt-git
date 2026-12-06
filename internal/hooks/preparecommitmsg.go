package hooks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MarkOne-dev/pkt-git/internal/gitx"
	"github.com/MarkOne-dev/pkt-git/internal/topology"
)

// PrepareCommitMsg enriches an empty Git commit message template with a
// commented semantic summary of staged Packet Tracer snapshot changes.
// It is a no-op when source is non-empty (e.g. -m, merge, squash, commit).
func PrepareCommitMsg(dir, msgFile, source string) error {
	if source != "" || msgFile == "" {
		return nil
	}
	repo := gitx.New(dir)
	if _, err := repo.Toplevel(); err != nil {
		return nil
	}

	staged, err := repo.CachedChangedFiles("ACMR", "snapshot/*/base.snapshot.xml")
	if err != nil || len(staged) == 0 {
		return nil
	}

	hasHead := true
	if _, err := repo.RevParse("HEAD"); err != nil {
		hasHead = false
	}

	var lines []string
	for _, snapRel := range staged {
		snapRel = filepath.ToSlash(snapRel)
		stagedBytes, err := repo.ShowFile("", snapRel)
		if err != nil {
			continue
		}
		afterDoc, err := topology.Parse(stagedBytes)
		if err != nil {
			continue
		}
		beforeDoc := &topology.Document{}
		if hasHead {
			if headBytes, err := repo.ShowFile("HEAD", snapRel); err == nil {
				if parsed, parseErr := topology.Parse(headBytes); parseErr == nil {
					beforeDoc = parsed
				}
			}
		}
		report := topology.Diff(beforeDoc, afterDoc)
		if report.IsEmpty() {
			continue
		}
		project := filepath.Base(filepath.Dir(snapRel))
		lines = append(lines, fmt.Sprintf("#   %s: %s", project, report.Summary()))
	}
	if len(lines) == 0 {
		return nil
	}

	existing, err := os.ReadFile(msgFile)
	if err != nil {
		return err
	}
	header := "# pkt-git detected network changes:\n" +
		strings.Join(lines, "\n") + "\n" +
		"# Tip: feat(network): <summary> | fix(network): <summary>\n#\n"

	return os.WriteFile(msgFile, append([]byte(header), existing...), 0o644)
}
