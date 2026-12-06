package cli

import (
	"os/exec"
	"strings"
	"testing"
)

func TestSetupNonInteractive(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", home+"/.gitconfig")

	// Pre-seed git identity so setup preserves it in non-interactive mode.
	if err := exec.Command("git", "config", "--global", "user.name", "Net Admin").Run(); err != nil {
		t.Fatal(err)
	}
	if err := exec.Command("git", "config", "--global", "user.email", "net@example.com").Run(); err != nil {
		t.Fatal(err)
	}

	code, stdout, stderr := runCLI("--lang", "en", "setup", "--non-interactive")
	if code != 0 {
		t.Fatalf("setup failed: code=%d stderr=%q", code, stderr)
	}
	for _, want := range []string{
		"language set to en",
		"git user.name = Net Admin",
		"git user.email = net@example.com",
		"synced agent skills",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout missing %q:\n%s", want, stdout)
		}
	}
}
