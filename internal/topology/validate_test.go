package topology

import (
	"strings"
	"testing"
)

func TestValidateStructureRejectsOrphanLink(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="ISR4321">Router</TYPE>
          <NAME>R1</NAME>
          <SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS>
      <LINK>
        <TYPE>eCopper</TYPE>
        <CABLE>
          <FROM>save-ref-id:1</FROM>
          <TO>save-ref-id:999</TO>
          <PORT>GigabitEthernet0/0</PORT>
          <PORT>FastEthernet0</PORT>
        </CABLE>
      </LINK>
    </LINKS>
  </NETWORK>
</PACKETTRACER5>`)

	err := ValidateStructure(xmlData)
	if err == nil {
		t.Fatal("expected error for orphan link reference, got nil")
	}
	if !strings.Contains(err.Error(), "missing device") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestValidateStructureRejectsDuplicatePort(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE><ENGINE><TYPE>Router</TYPE><NAME>R1</NAME><SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID></ENGINE></DEVICE>
      <DEVICE><ENGINE><TYPE>Switch</TYPE><NAME>SW1</NAME><SAVE_REF_ID>save-ref-id:2</SAVE_REF_ID></ENGINE></DEVICE>
      <DEVICE><ENGINE><TYPE>Switch</TYPE><NAME>SW2</NAME><SAVE_REF_ID>save-ref-id:3</SAVE_REF_ID></ENGINE></DEVICE>
    </DEVICES>
    <LINKS>
      <LINK><TYPE>eCopper</TYPE><CABLE><FROM>save-ref-id:1</FROM><TO>save-ref-id:2</TO><PORT>Gi0/0</PORT><PORT>Fa0/1</PORT></CABLE></LINK>
      <LINK><TYPE>eCopper</TYPE><CABLE><FROM>save-ref-id:1</FROM><TO>save-ref-id:3</TO><PORT>Gi0/0</PORT><PORT>Fa0/1</PORT></CABLE></LINK>
    </LINKS>
  </NETWORK>
</PACKETTRACER5>`)

	err := ValidateStructure(xmlData)
	if err == nil {
		t.Fatal("expected error for duplicate port, got nil")
	}
	if !strings.Contains(err.Error(), "connected multiple times") {
		t.Fatalf("unexpected error: %v", err)
	}
}
