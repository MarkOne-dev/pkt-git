package topology

import (
	"strings"
	"testing"
)

const wirelessXML = `<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="AccessPoint-PT">AccessPoint</TYPE>
          <NAME>AP1</NAME>
          <SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID>
          <MODULE>
            <SLOT>
              <MODULE>
                <PORT>
                  <TYPE>eAccessPointWirelessG</TYPE>
                  <CHANNEL>6</CHANNEL>
                  <CHANNEL5GHZ>0</CHANNEL5GHZ>
                  <COVERAGERANGE>140</COVERAGERANGE>
                </PORT>
              </MODULE>
            </SLOT>
          </MODULE>
          <WIRELESS_SERVER>
            <WIRELESS_COMMON>
              <NETWORK_MODE>3</NETWORK_MODE>
              <SSID>CORP_WIFI</SSID>
              <ENCRYPT_TYPE>4</ENCRYPT_TYPE>
              <AUTHEN_TYPE>4</AUTHEN_TYPE>
              <RADIO_BAND>0</RADIO_BAND>
              <WEP_PROCESS><KEY>SecretKey123</KEY></WEP_PROCESS>
            </WIRELESS_COMMON>
          </WIRELESS_SERVER>
        </ENGINE>
      </DEVICE>
      <DEVICE>
        <ENGINE>
          <TYPE model="Laptop-PT">Laptop</TYPE>
          <NAME>LAP1</NAME>
          <SAVE_REF_ID>save-ref-id:2</SAVE_REF_ID>
          <MODULE>
            <SLOT>
              <MODULE>
                <PORT>
                  <TYPE>eHostWirelessN</TYPE>
                </PORT>
              </MODULE>
            </SLOT>
          </MODULE>
          <WIRELESS_CLIENT>
            <WIRELESS_COMMON><NETWORK_MODE>7</NETWORK_MODE></WIRELESS_COMMON>
            <CURRENT_PROFILE>
              <WIRELESS_PROFILE>
                <SSID>CORP_WIFI</SSID>
                <AUTHEN_TYPE>4</AUTHEN_TYPE>
                <ENCRYPT_TYPE>4</ENCRYPT_TYPE>
                <CHANNEL>6</CHANNEL>
                <VLAN>10</VLAN>
              </WIRELESS_PROFILE>
            </CURRENT_PROFILE>
          </WIRELESS_CLIENT>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS/>
  </NETWORK>
</PACKETTRACER5>`

func TestParseWirelessDevicesAndRedactSecrets(t *testing.T) {
	doc, err := Parse([]byte(wirelessXML))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Devices) != 2 {
		t.Fatalf("Devices = %d, want 2", len(doc.Devices))
	}

	ap := doc.Devices[0]
	if ap.WirelessConfig == nil || ap.WirelessConfig.Server == nil {
		t.Fatalf("AP1 WirelessConfig missing: %+v", ap.WirelessConfig)
	}
	if ap.WirelessConfig.Role != "ap" || ap.WirelessConfig.Server.SSID != "CORP_WIFI" || ap.WirelessConfig.Server.Channel != "6" {
		t.Fatalf("unexpected AP1 wireless config: %+v", ap.WirelessConfig)
	}
	rawJSON, err := ap.WirelessConfig.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawJSON), "SecretKey123") {
		t.Fatalf("wireless JSON leaked secret key:\n%s", rawJSON)
	}

	lap := doc.Devices[1]
	if lap.WirelessConfig == nil || lap.WirelessConfig.Client == nil {
		t.Fatalf("LAP1 WirelessConfig missing: %+v", lap.WirelessConfig)
	}
	if lap.WirelessConfig.Role != "client" || lap.WirelessConfig.Client.SSID != "CORP_WIFI" || lap.WirelessConfig.Client.VLAN != "10" {
		t.Fatalf("unexpected LAP1 wireless config: %+v", lap.WirelessConfig)
	}
}

func TestDiffDetectsWirelessChanges(t *testing.T) {
	before, err := Parse([]byte(wirelessXML))
	if err != nil {
		t.Fatal(err)
	}
	modified := strings.ReplaceAll(wirelessXML, "CORP_WIFI", "GUEST_WIFI")
	after, err := Parse([]byte(modified))
	if err != nil {
		t.Fatal(err)
	}

	report := Diff(before, after)
	if len(report.ModifiedDevices) != 2 {
		t.Fatalf("ModifiedDevices = %d, want 2", len(report.ModifiedDevices))
	}
	if !strings.Contains(report.Summary(), "wireless") {
		t.Fatalf("summary missing wireless tag: %q", report.Summary())
	}
}
