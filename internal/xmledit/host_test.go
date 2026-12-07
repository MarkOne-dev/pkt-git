package xmledit

import (
	"strings"
	"testing"
)

const hostEditFixture = `<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="PC-PT">Pc</TYPE>
          <NAME>PC1</NAME>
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
  </NETWORK>
</PACKETTRACER5>`

func TestSetHostIPAndDHCP(t *testing.T) {
	updated, err := SetHostIP([]byte(hostEditFixture), "PC1", "10.0.1.20", "255.255.255.0", "10.0.1.1", "8.8.8.8")
	if err != nil {
		t.Fatalf("SetHostIP: %v", err)
	}
	text := string(updated)
	for _, want := range []string{
		"<IP>10.0.1.20</IP>",
		"<SUBNET>255.255.255.0</SUBNET>",
		"<PORT_GATEWAY>10.0.1.1</PORT_GATEWAY>",
		"<GATEWAY>10.0.1.1</GATEWAY>",
		"<PORT_DNS>8.8.8.8</PORT_DNS>",
		"<SERVER_IP>8.8.8.8</SERVER_IP>",
		"<PORT_DHCP_ENABLE>false</PORT_DHCP_ENABLE>",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("updated XML missing %q:\n%s", want, text)
		}
	}

	// Switch back to DHCP
	dhcpBytes, err := SetHostDHCP(updated, "PC1")
	if err != nil {
		t.Fatalf("SetHostDHCP: %v", err)
	}
	dhcpText := string(dhcpBytes)
	if !strings.Contains(dhcpText, "<PORT_DHCP_ENABLE>true</PORT_DHCP_ENABLE>") || !strings.Contains(dhcpText, "<IP/>") {
		t.Fatalf("unexpected DHCP XML:\n%s", dhcpText)
	}

	// Invalid IPv4 should fail
	if _, err := SetHostIP([]byte(hostEditFixture), "PC1", "not-an-ip", "255.255.255.0", "", ""); err == nil {
		t.Fatal("expected error for invalid IPv4")
	}
}
