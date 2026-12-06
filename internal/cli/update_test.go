package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunUpdateCheckAndInstall(t *testing.T) {
	newPayload := []byte("new-pkt-binary-payload")
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases/latest":
			_ = json.NewEncoder(w).Encode(githubRelease{
				TagName: "v0.2.0",
				Assets: []githubAsset{
					{
						Name:               "pkt_linux_amd64",
						BrowserDownloadURL: srv.URL + "/download/pkt_linux_amd64",
					},
				},
			})
		case "/download/pkt_linux_amd64":
			_, _ = w.Write(newPayload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "pkt")
	if err := os.WriteFile(target, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	// 1. Check only: should report available update without modifying binary.
	var buf bytes.Buffer
	if err := runUpdate(context.Background(), &buf, srv.URL, "0.1.0", target, "linux", "amd64", true); err != nil {
		t.Fatalf("check failed: %v", err)
	}
	if !strings.Contains(buf.String(), "0.1.0 -> v0.2.0") {
		t.Fatalf("unexpected check output: %q", buf.String())
	}
	got, _ := os.ReadFile(target)
	if string(got) != "old-binary" {
		t.Fatalf("check mode modified binary: %q", string(got))
	}

	// 2. Full update: should replace binary atomically.
	buf.Reset()
	if err := runUpdate(context.Background(), &buf, srv.URL, "0.1.0", target, "linux", "amd64", false); err != nil {
		t.Fatalf("update failed: %v", err)
	}
	if !strings.Contains(buf.String(), "updated pkt-git to v0.2.0") {
		t.Fatalf("unexpected update output: %q", buf.String())
	}
	got, _ = os.ReadFile(target)
	if !bytes.Equal(got, newPayload) {
		t.Fatalf("binary not updated: got %q", string(got))
	}

	// 3. Already up to date.
	buf.Reset()
	if err := runUpdate(context.Background(), &buf, srv.URL, "v0.2.0", target, "linux", "amd64", false); err != nil {
		t.Fatalf("up-to-date check failed: %v", err)
	}
	if !strings.Contains(buf.String(), "already up to date") {
		t.Fatalf("unexpected up-to-date output: %q", buf.String())
	}
}
