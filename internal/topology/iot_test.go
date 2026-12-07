package topology

import (
	"strings"
	"testing"
)

const iotXML = `<?xml version="1.0" encoding="utf-8"?>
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
                    <NAME>main.py</NAME>
                    <LANGUAGE>python</LANGUAGE>
                    <CONTENT>from gpio import *
digitalWrite(1, HIGH)
</CONTENT>
                  </FILE>
                </FILES>
              </PROJECT>
            </PROJECTS>
          </PROGRAMMING>
        </ENGINE>
      </DEVICE>
      <DEVICE>
        <ENGINE>
          <TYPE model="MCU-PT">MCU</TYPE>
          <NAME>MCU1</NAME>
          <SAVE_REF_ID>save-ref-id:2</SAVE_REF_ID>
          <IoTProperties>
            <ServerRegistration>
              <ServerIP>192.168.1.100</ServerIP>
            </ServerRegistration>
          </IoTProperties>
          <PROGRAMMING>
            <SCRIPTS>
              <SCRIPT>
                <NAME>loop.js</NAME>
                <CONTENT>function loop() { delay(1000); }</CONTENT>
              </SCRIPT>
            </SCRIPTS>
          </PROGRAMMING>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS/>
  </NETWORK>
</PACKETTRACER5>`

func TestParseIoTAndOTDevices(t *testing.T) {
	doc, err := Parse([]byte(iotXML))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Devices) != 2 {
		t.Fatalf("Devices = %d, want 2", len(doc.Devices))
	}

	sbc := doc.Devices[0]
	if sbc.IoTConfig == nil || sbc.IoTConfig.Category != "sbc" || len(sbc.IoTConfig.Scripts) != 1 {
		t.Fatalf("unexpected SBC1 IoTConfig: %+v", sbc.IoTConfig)
	}
	if sbc.IoTConfig.Scripts[0].Language != "python" || sbc.IoTConfig.Scripts[0].Lines != 2 {
		t.Fatalf("unexpected SBC1 script: %+v", sbc.IoTConfig.Scripts[0])
	}

	mcu := doc.Devices[1]
	if mcu.IoTConfig == nil || mcu.IoTConfig.Category != "mcu" || mcu.IoTConfig.RegistrationServer != "192.168.1.100" {
		t.Fatalf("unexpected MCU1 IoTConfig: %+v", mcu.IoTConfig)
	}
	if len(mcu.IoTConfig.Scripts) != 1 || mcu.IoTConfig.Scripts[0].Language != "javascript" {
		t.Fatalf("unexpected MCU1 script: %+v", mcu.IoTConfig.Scripts)
	}
}

func TestDiffDetectsIoTScriptChanges(t *testing.T) {
	before, err := Parse([]byte(iotXML))
	if err != nil {
		t.Fatal(err)
	}
	modified := strings.Replace(iotXML, "digitalWrite(1, HIGH)", "digitalWrite(1, LOW)", 1)
	after, err := Parse([]byte(modified))
	if err != nil {
		t.Fatal(err)
	}

	report := Diff(before, after)
	if len(report.ModifiedDevices) != 1 || report.ModifiedDevices[0].Name != "SBC1" {
		t.Fatalf("unexpected ModifiedDevices: %+v", report.ModifiedDevices)
	}
	if !strings.Contains(report.Summary(), "iot") {
		t.Fatalf("summary missing iot highlight: %q", report.Summary())
	}
}
