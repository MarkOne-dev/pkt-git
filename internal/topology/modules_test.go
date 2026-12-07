package topology

import (
	"strings"
	"testing"
)

const modulesXML = `<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="2811">Router</TYPE>
          <NAME>R1</NAME>
          <SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID>
          <RUNNINGCONFIG><LINE>hostname R1</LINE></RUNNINGCONFIG>
          <MODULE>
            <TYPE>eNonRemovableModule</TYPE>
            <MODEL/>
            <SLOT>
              <TYPE>eNonRemovableModule</TYPE>
              <MODULE>
                <TYPE>eNonRemovableModule</TYPE>
                <MODEL/>
                <SLOT>
                  <TYPE>eInterfaceCard</TYPE>
                </SLOT>
                <SLOT>
                  <TYPE>eInterfaceCard</TYPE>
                  <MODULE>
                    <TYPE>eInterfaceCard</TYPE>
                    <MODEL>HWIC-2T</MODEL>
                    <PORT><TYPE>eSmartSerial</TYPE></PORT>
                    <PORT><TYPE>eSmartSerial</TYPE></PORT>
                  </MODULE>
                </SLOT>
              </MODULE>
            </SLOT>
          </MODULE>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS/>
  </NETWORK>
</PACKETTRACER5>`

func TestParseHardwareModulesAndDiff(t *testing.T) {
	doc, err := Parse([]byte(modulesXML))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Devices) != 1 || len(doc.Devices[0].Modules) != 1 {
		t.Fatalf("unexpected modules: %+v", doc.Devices)
	}
	mod := doc.Devices[0].Modules[0]
	if mod.Model != "HWIC-2T" || mod.Ports != 2 || mod.SlotType != "eInterfaceCard" {
		t.Fatalf("unexpected module: %+v", mod)
	}

	// Swap HWIC-2T -> WIC-1T and verify Diff detects hardware change even with RunningConfig present.
	modified := strings.Replace(modulesXML, "HWIC-2T", "WIC-1T", 1)
	after, err := Parse([]byte(modified))
	if err != nil {
		t.Fatal(err)
	}
	report := Diff(doc, after)
	if len(report.ModifiedDevices) != 1 {
		t.Fatalf("ModifiedDevices = %d, want 1", len(report.ModifiedDevices))
	}
	if !strings.Contains(report.Summary(), "hardware") {
		t.Fatalf("summary missing hardware tag: %q", report.Summary())
	}
}
