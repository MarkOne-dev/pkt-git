package snapshot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncExtractsIoTMetadataAndScripts(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="SBC-PT">SBC</TYPE>
          <NAME>SBC1</NAME>
          <SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID>
          <PROGRAMMING>
            <PROJECTS>
              <PROJECT>
                <FILES>
                  <FILE>
                    <NAME>sensor.py</NAME>
                    <CONTENT>print("ok")</CONTENT>
                  </FILE>
                </FILES>
              </PROJECT>
            </PROJECTS>
          </PROGRAMMING>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS/>
  </NETWORK>
</PACKETTRACER5>`

	dir := t.TempDir()
	xmlPath := filepath.Join(dir, "base.snapshot.xml")
	if err := os.WriteFile(xmlPath, []byte(xmlData), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Sync(xmlPath)
	if err != nil {
		t.Fatalf("Sync: %v", err)
	}
	if res.IoTCount != 1 || res.ScriptCount != 1 {
		t.Fatalf("IoTCount=%d ScriptCount=%d, want 1, 1", res.IoTCount, res.ScriptCount)
	}

	scriptBytes, err := os.ReadFile(filepath.Join(dir, "scripts", "SBC1_sensor.py"))
	if err != nil {
		t.Fatalf("read extracted script: %v", err)
	}
	if !strings.Contains(string(scriptBytes), `print("ok")`) {
		t.Fatalf("unexpected script content: %q", string(scriptBytes))
	}

	if _, err := os.Stat(filepath.Join(dir, "iot", "SBC1.json")); err != nil {
		t.Fatalf("missing iot/SBC1.json: %v", err)
	}
}
