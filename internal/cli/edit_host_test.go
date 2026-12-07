package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEditSetHostIPAndDHCP(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="PC-PT">Pc</TYPE>
          <NAME>PC1</NAME>
          <SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID>
          <GATEWAY/>
          <DNS_CLIENT><SERVER_IP/></DNS_CLIENT>
          <MODULE>
            <SLOT>
              <MODULE>
                <PORT>
                  <TYPE>eCopperFastEthernet</TYPE>
                  <IP/>
                  <SUBNET/>
                  <PORT_GATEWAY/>
                  <PORT_DNS/>
                  <PORT_DHCP_ENABLE>true</PORT_DHCP_ENABLE>
                </PORT>
              </MODULE>
            </SLOT>
          </MODULE>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS/>
  </NETWORK>
</PACKETTRACER5>`

	dir := t.TempDir()
	snapDir := filepath.Join(dir, "snapshot", "lab")
	if err := os.MkdirAll(snapDir, 0o755); err != nil {
		t.Fatal(err)
	}
	xmlPath := filepath.Join(snapDir, "base.snapshot.xml")
	if err := os.WriteFile(xmlPath, []byte(xmlData), 0o644); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI("edit", "sethostip", xmlPath, "PC1", "192.168.50.10", "255.255.255.0", "192.168.50.1", "1.1.1.1")
	if code != 0 {
		t.Fatalf("sethostip failed: code=%d stderr=%q", code, stderr)
	}

	hostJSON, err := os.ReadFile(filepath.Join(snapDir, "hosts", "PC1.json"))
	if err != nil {
		t.Fatalf("read hosts/PC1.json: %v", err)
	}
	if !strings.Contains(string(hostJSON), `"ip": "192.168.50.10"`) || !strings.Contains(string(hostJSON), `"dhcp_enabled": false`) {
		t.Fatalf("unexpected hosts/PC1.json:\n%s", hostJSON)
	}

	code, _, stderr = runCLI("edit", "sethostdhcp", xmlPath, "PC1")
	if code != 0 {
		t.Fatalf("sethostdhcp failed: code=%d stderr=%q", code, stderr)
	}
	hostJSON, err = os.ReadFile(filepath.Join(snapDir, "hosts", "PC1.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(hostJSON), `"dhcp_enabled": true`) {
		t.Fatalf("expected dhcp_enabled true:\n%s", hostJSON)
	}
}
