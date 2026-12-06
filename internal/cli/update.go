package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/MarkOne-dev/pkt-git/internal/cli/ui"
	"github.com/MarkOne-dev/pkt-git/internal/config"
	"github.com/MarkOne-dev/pkt-git/internal/fsx"
)

const defaultGitHubAPIBase = "https://api.github.com/repos/MarkOne-dev/pkt-git"

type githubRelease struct {
	TagName string        `json:"tag_name"`
	Assets  []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func newUpdateCmd() *cobra.Command {
	var checkOnly bool

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for or install the latest pkt-git release",
		Example: "  pkt update --check    # check if a newer release is available\n" +
			"  pkt update            # download and install the latest release",
		Args: exactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			apiBase := strings.TrimRight(os.Getenv("PKTG_API_BASE"), "/")
			if apiBase == "" {
				apiBase = defaultGitHubAPIBase
			}

			execPath, err := os.Executable()
			if err != nil {
				return fmt.Errorf("update: locate executable: %w", err)
			}
			if resolved, err := filepath.EvalSymlinks(execPath); err == nil {
				execPath = resolved
			}

			return runUpdate(cmd.Context(), out, apiBase, config.Version, execPath, runtime.GOOS, runtime.GOARCH, checkOnly)
		},
	}

	cmd.Flags().BoolVar(&checkOnly, "check", false, "check for updates without modifying the binary")
	return cmd
}

func runUpdate(ctx context.Context, out io.Writer, apiBase, currentVersion, execPath, goos, goarch string, checkOnly bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	client := &http.Client{Timeout: 60 * time.Second}

	rel, err := fetchLatestRelease(ctx, client, apiBase)
	if err != nil {
		return err
	}

	cmp := compareSemver(currentVersion, rel.TagName)
	if cmp >= 0 {
		ui.Success(out, "pkt-git is already up to date (%s)", currentVersion)
		return nil
	}

	ui.Info(out, "new release available: %s -> %s", currentVersion, rel.TagName)
	if checkOnly {
		fmt.Fprintln(out, "Run 'pkt update' to install the latest release.")
		return nil
	}

	assetName := releaseAssetName(goos, goarch)
	var downloadURL string
	for _, a := range rel.Assets {
		if a.Name == assetName {
			downloadURL = a.BrowserDownloadURL
			break
		}
	}
	if downloadURL == "" {
		return fmt.Errorf("update: release %s does not include asset %s", rel.TagName, assetName)
	}

	payload, err := downloadAsset(ctx, client, downloadURL)
	if err != nil {
		return err
	}
	if err := replaceExecutable(execPath, payload, goos); err != nil {
		return fmt.Errorf("update: replace %s: %w", execPath, err)
	}

	ui.Success(out, "updated pkt-git to %s (%s)", rel.TagName, execPath)
	return nil
}

func fetchLatestRelease(ctx context.Context, client *http.Client, apiBase string) (githubRelease, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+"/releases/latest", nil)
	if err != nil {
		return githubRelease{}, fmt.Errorf("update: build request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "pkt-git-updater")

	resp, err := client.Do(req)
	if err != nil {
		return githubRelease{}, fmt.Errorf("update: fetch latest release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return githubRelease{}, fmt.Errorf("update: GitHub API returned HTTP %d", resp.StatusCode)
	}

	var rel githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return githubRelease{}, fmt.Errorf("update: decode release metadata: %w", err)
	}
	if rel.TagName == "" {
		return githubRelease{}, fmt.Errorf("update: release metadata missing tag_name")
	}
	return rel, nil
}

func downloadAsset(ctx context.Context, client *http.Client, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("update: build download request: %w", err)
	}
	req.Header.Set("User-Agent", "pkt-git-updater")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("update: download binary: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("update: download returned HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("update: read binary payload: %w", err)
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("update: downloaded binary is empty")
	}
	return data, nil
}

func replaceExecutable(execPath string, data []byte, goos string) error {
	if goos == "windows" {
		backup := execPath + ".old"
		_ = os.Remove(backup)
		if err := os.Rename(execPath, backup); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return fsx.WriteFileAtomic(execPath, data, 0o755)
}

func releaseAssetName(goos, goarch string) string {
	name := fmt.Sprintf("pkt_%s_%s", goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

func compareSemver(current, latest string) int {
	a := parseSemver(current)
	b := parseSemver(latest)
	for i := 0; i < 3; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}
	return 0
}

func parseSemver(raw string) [3]int {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		n, err := strconv.Atoi(parts[i])
		if err == nil {
			out[i] = n
		}
	}
	return out
}
