package topology

import (
	"strings"
	"testing"
)

const hostServerXML = `<?xml version="1.0" encoding="utf-8"?>
<PACKETTRACER5>
  <NETWORK>
    <DEVICES>
      <DEVICE>
        <ENGINE>
          <TYPE model="PC-PT">Pc</TYPE>
          <NAME>PC1</NAME>
          <SAVE_REF_ID>save-ref-id:1</SAVE_REF_ID>
          <GATEWAY>192.168.10.1</GATEWAY>
          <DNS_CLIENT><SERVER_IP>192.168.10.10</SERVER_IP></DNS_CLIENT>
          <MODULE>
            <TYPE>eNonRemovableModule</TYPE>
            <SLOT>
              <MODULE>
                <MODEL>PT-HOST-NM-1CFE</MODEL>
                <PORT>
                  <TYPE>eCopperFastEthernet</TYPE>
                  <MACADDRESS>00D0.97AC.5542</MACADDRESS>
                  <IP>192.168.10.20</IP>
                  <SUBNET>255.255.255.0</SUBNET>
                  <PORT_GATEWAY>192.168.10.1</PORT_GATEWAY>
                  <PORT_DNS>192.168.10.10</PORT_DNS>
                  <PORT_DHCP_ENABLE>false</PORT_DHCP_ENABLE>
                </PORT>
              </MODULE>
            </SLOT>
          </MODULE>
        </ENGINE>
      </DEVICE>
      <DEVICE>
        <ENGINE>
          <TYPE model="Server-PT">Server</TYPE>
          <NAME>SRV1</NAME>
          <SAVE_REF_ID>save-ref-id:2</SAVE_REF_ID>
          <GATEWAY>192.168.10.1</GATEWAY>
          <MODULE>
            <SLOT>
              <MODULE>
                <MODEL>PT-HOST-NM-1CFE</MODEL>
                <PORT>
                  <TYPE>eCopperFastEthernet</TYPE>
                  <IP>192.168.10.10</IP>
                  <SUBNET>255.255.255.0</SUBNET>
                  <PORT_DHCP_ENABLE>false</PORT_DHCP_ENABLE>
                </PORT>
              </MODULE>
            </SLOT>
          </MODULE>
          <HTTP_SERVER><ENABLED>1</ENABLED></HTTP_SERVER>
          <HTTPS_SERVER><HTTPSENABLED>1</HTTPSENABLED></HTTPS_SERVER>
          <NTP_SERVER><ENABLED>1</ENABLED></NTP_SERVER>
          <SYSLOG_SERVER><ENABLED>0</ENABLED></SYSLOG_SERVER>
          <DNS_SERVER>
            <ENABLED>1</ENABLED>
            <NAMESERVER-DATABASE>
              <RESOURCE-RECORD>
                <TYPE>A-REC</TYPE>
                <NAME>www.lab.local</NAME>
                <TTL>86400</TTL>
                <IPADDRESS>192.168.10.10</IPADDRESS>
              </RESOURCE-RECORD>
            </NAMESERVER-DATABASE>
          </DNS_SERVER>
          <DHCP_SERVERS>
            <ASSOCIATED_PORTS>
              <ASSOCIATED_PORT>
                <NAME>FastEthernet0</NAME>
                <DHCP_SERVER>
                  <ENABLED>1</ENABLED>
                  <POOLS>
                    <POOL>
                      <NAME>LAN_POOL</NAME>
                      <NETWORK>192.168.10.0</NETWORK>
                      <MASK>255.255.255.0</MASK>
                      <DEFAULT_ROUTER>192.168.10.1</DEFAULT_ROUTER>
                      <START_IP>192.168.10.50</START_IP>
                      <END_IP>192.168.10.200</END_IP>
                      <DNS_SERVER>192.168.10.10</DNS_SERVER>
                      <MAX_USERS>150</MAX_USERS>
                      <DOMAIN_NAME>lab.local</DOMAIN_NAME>
                    </POOL>
                  </POOLS>
                </DHCP_SERVER>
              </ASSOCIATED_PORT>
            </ASSOCIATED_PORTS>
          </DHCP_SERVERS>
          <FTP_SERVER>
            <ENABLED>1</ENABLED>
            <USER_ACCOUNT_MNGR>
              <ACCOUNT><USERNAME>cisco</USERNAME><PERMISSIONS>RWDNL</PERMISSIONS></ACCOUNT>
            </USER_ACCOUNT_MNGR>
          </FTP_SERVER>
          <EMAIL_SERVER>
            <SMTP_ENABLED>1</SMTP_ENABLED>
            <POP3_ENABLED>1</POP3_ENABLED>
            <SMTP_DOMAIN>lab.local</SMTP_DOMAIN>
            <USER0>alice</USER0>
            <USER1>bob</USER1>
          </EMAIL_SERVER>
        </ENGINE>
      </DEVICE>
    </DEVICES>
    <LINKS/>
  </NETWORK>
</PACKETTRACER5>`

func TestParseHostAndServerServices(t *testing.T) {
	doc, err := Parse([]byte(hostServerXML))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if len(doc.Devices) != 2 {
		t.Fatalf("Devices = %d, want 2", len(doc.Devices))
	}

	pc := doc.Devices[0]
	if pc.HostConfig == nil || len(pc.HostConfig.Ports) != 1 {
		t.Fatalf("PC1 HostConfig missing or empty: %+v", pc.HostConfig)
	}
	if pc.HostConfig.Ports[0].IP != "192.168.10.20" || pc.HostConfig.Gateway != "192.168.10.1" {
		t.Fatalf("unexpected PC1 host config: %+v", pc.HostConfig)
	}
	if pc.ServerServices != nil {
		t.Fatalf("PC1 should not have ServerServices")
	}

	srv := doc.Devices[1]
	if srv.ServerServices == nil {
		t.Fatal("SRV1 ServerServices is nil")
	}
	if !srv.ServerServices.HTTP.Enabled || !srv.ServerServices.HTTP.HTTPSEnabled || !srv.ServerServices.NTPEnabled {
		t.Fatalf("unexpected SRV1 service flags: %+v", srv.ServerServices)
	}
	if len(srv.ServerServices.DNS.Records) != 1 || srv.ServerServices.DNS.Records[0].Name != "www.lab.local" {
		t.Fatalf("unexpected DNS records: %+v", srv.ServerServices.DNS.Records)
	}
	if len(srv.ServerServices.DHCP.Ports) != 1 || len(srv.ServerServices.DHCP.Ports[0].Pools) != 1 {
		t.Fatalf("unexpected DHCP pools: %+v", srv.ServerServices.DHCP)
	}
	if len(srv.ServerServices.Email.Users) != 2 || srv.ServerServices.Email.Domain != "lab.local" {
		t.Fatalf("unexpected Email config: %+v", srv.ServerServices.Email)
	}
}

func TestDiffDetectsHostAndServerChanges(t *testing.T) {
	before, err := Parse([]byte(hostServerXML))
	if err != nil {
		t.Fatal(err)
	}
	modifiedXML := strings.Replace(hostServerXML, "192.168.10.20", "192.168.10.25", 1)
	modifiedXML = strings.Replace(modifiedXML, "www.lab.local", "api.lab.local", 1)
	after, err := Parse([]byte(modifiedXML))
	if err != nil {
		t.Fatal(err)
	}

	report := Diff(before, after)
	if len(report.ModifiedDevices) != 2 {
		t.Fatalf("ModifiedDevices = %d, want 2", len(report.ModifiedDevices))
	}
	summary := report.Summary()
	if !strings.Contains(summary, "PC1") || !strings.Contains(summary, "SRV1") {
		t.Fatalf("unexpected summary: %q", summary)
	}
}
