// Package topology parses a decoded Packet Tracer XML document into ordered
// devices, links, and endpoints. It does not touch the filesystem.
package topology

import (
	"encoding/xml"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrNoNetwork reports an XML document without a NETWORK element.
var ErrNoNetwork = errors.New("topology: XML document has no NETWORK element")

var refPattern = regexp.MustCompile(`^save-ref-id:(\d+)$`)

// Endpoint is one side of a cable: a device name and a physical port.
type Endpoint struct {
	Name string `json:"name"`
	Port string `json:"port"`
}

// Link is a cable between two topology endpoints.
type Link struct {
	LinkType string   `json:"link_type"`
	From     Endpoint `json:"from"`
	To       Endpoint `json:"to"`
}

// Device is a topology device and its CLI configuration.
type Device struct {
	Name           string           `json:"name"`
	Type           string           `json:"type"`
	Model          string           `json:"model"`
	Ref            string           `json:"ref"`
	Modules        []HardwareModule `json:"-"`
	RunningConfig  []string         `json:"-"`
	StartupConfig  []string         `json:"-"`
	HostConfig     *HostConfig      `json:"-"`
	ServerServices *ServerServices  `json:"-"`
	WirelessConfig *WirelessConfig  `json:"-"`
	IoTConfig      *IoTConfig       `json:"-"`
}

// Document is the parsed topology in document order.
type Document struct {
	Root    string
	Devices []Device
	Links   []Link
}

type xmlDocument struct {
	XMLName xml.Name
	Network *xmlNetwork `xml:"NETWORK"`
}

type xmlNetwork struct {
	Devices struct {
		Device []xmlDevice `xml:"DEVICE"`
	} `xml:"DEVICES"`
	Links struct {
		Link []xmlLink `xml:"LINK"`
	} `xml:"LINKS"`
}

type xmlDevice struct {
	Engine *xmlEngine `xml:"ENGINE"`
}

type xmlEngine struct {
	Type           xmlType            `xml:"TYPE"`
	Name           string             `xml:"NAME"`
	SaveRefID      string             `xml:"SAVE_REF_ID"`
	RunningConfig  *xmlConfig         `xml:"RUNNINGCONFIG"`
	StartupConfig  *xmlConfig         `xml:"STARTUPCONFIG"`
	Modules        []xmlModule        `xml:"MODULE"`
	Gateway        string             `xml:"GATEWAY"`
	DNSClient      *xmlDNSClient      `xml:"DNS_CLIENT"`
	HTTPServer     *xmlEnabled        `xml:"HTTP_SERVER"`
	HTTPSServer    *xmlHTTPS          `xml:"HTTPS_SERVER"`
	DNSServer      *xmlDNSServer      `xml:"DNS_SERVER"`
	DHCPServers    *xmlDHCPTop        `xml:"DHCP_SERVERS"`
	FTPServer      *xmlFTPServer      `xml:"FTP_SERVER"`
	NTPServer      *xmlEnabled        `xml:"NTP_SERVER"`
	SyslogServer   *xmlEnabled        `xml:"SYSLOG_SERVER"`
	ACSServer      *xmlEnabled        `xml:"ACS_SERVER"`
	EmailServer    *xmlEmailBlock     `xml:"EMAIL_SERVER"`
	WirelessServer *xmlWirelessServer `xml:"WIRELESS_SERVER"`
	WirelessClient *xmlWirelessClient `xml:"WIRELESS_CLIENT"`
	Programming    *xmlProgramming    `xml:"PROGRAMMING"`
	IoTProperties  *xmlIoTProperties  `xml:"IoTProperties"`
	IOEClient      *xmlIOEClient      `xml:"IOE_CLIENT"`
}

type xmlModule struct {
	Model   string      `xml:"MODEL"`
	Ports   []xmlPort   `xml:"PORT"`
	Slots   []xmlSlot   `xml:"SLOT"`
	Modules []xmlModule `xml:"MODULE"`
}

type xmlSlot struct {
	Type    string      `xml:"TYPE"`
	Modules []xmlModule `xml:"MODULE"`
}

type xmlPort struct {
	Type           string `xml:"TYPE"`
	MACAddress     string `xml:"MACADDRESS"`
	IP             string `xml:"IP"`
	Subnet         string `xml:"SUBNET"`
	Gateway        string `xml:"PORT_GATEWAY"`
	DNS            string `xml:"PORT_DNS"`
	DHCPEnabled    string `xml:"PORT_DHCP_ENABLE"`
	IPv6Enabled    string `xml:"IPV6_ENABLED"`
	IPv6Autoconfig string `xml:"IPV6_ADDRESS_AUTOCONFIG"`
	Channel        string `xml:"CHANNEL"`
	Channel5GHz    string `xml:"CHANNEL5GHZ"`
	CoverageRange  string `xml:"COVERAGERANGE"`
}

type xmlWirelessCommon struct {
	NetworkMode       string `xml:"NETWORK_MODE"`
	SSID              string `xml:"SSID"`
	EncryptType       string `xml:"ENCRYPT_TYPE"`
	AuthenType        string `xml:"AUTHEN_TYPE"`
	RadioBand         string `xml:"RADIO_BAND"`
	StandardChannel   string `xml:"STANDARD_CHANNEL"`
	StandardChannel5G string `xml:"STANDARD_CHANNEL5G"`
}

type xmlWirelessServer struct {
	Common xmlWirelessCommon `xml:"WIRELESS_COMMON"`
}

type xmlWirelessProfile struct {
	SSID        string `xml:"SSID"`
	RadioBand   string `xml:"RADIO_BAND"`
	AuthenType  string `xml:"AUTHEN_TYPE"`
	EncryptType string `xml:"ENCRYPT_TYPE"`
	Channel     string `xml:"CHANNEL"`
	VLAN        string `xml:"VLAN"`
}

type xmlWirelessClient struct {
	Common         xmlWirelessCommon `xml:"WIRELESS_COMMON"`
	CurrentProfile struct {
		Profile xmlWirelessProfile `xml:"WIRELESS_PROFILE"`
	} `xml:"CURRENT_PROFILE"`
}

type xmlProgramming struct {
	Projects struct {
		Project []struct {
			Files struct {
				File []struct {
					Name     string `xml:"NAME"`
					Language string `xml:"LANGUAGE"`
					Content  string `xml:"CONTENT"`
				} `xml:"FILE"`
			} `xml:"FILES"`
		} `xml:"PROJECT"`
	} `xml:"PROJECTS"`
	Scripts struct {
		Script []struct {
			Name     string `xml:"NAME"`
			Language string `xml:"LANGUAGE"`
			Content  string `xml:"CONTENT"`
		} `xml:"SCRIPT"`
	} `xml:"SCRIPTS"`
}

type xmlIoTProperties struct {
	ServerRegistration struct {
		ServerIP string `xml:"ServerIP"`
	} `xml:"ServerRegistration"`
}

type xmlIOEClient struct {
	ServerIP string `xml:"SERVER_IP"`
}

type xmlDNSClient struct {
	ServerIP string `xml:"SERVER_IP"`
}

type xmlEnabled struct {
	Enabled string `xml:"ENABLED"`
}

type xmlHTTPS struct {
	HTTPSEnabled string `xml:"HTTPSENABLED"`
}

type xmlDNSServer struct {
	Enabled string `xml:"ENABLED"`
	DB      struct {
		Records []struct {
			Type      string `xml:"TYPE"`
			Name      string `xml:"NAME"`
			TTL       string `xml:"TTL"`
			IPAddress string `xml:"IPADDRESS"`
		} `xml:"RESOURCE-RECORD"`
	} `xml:"NAMESERVER-DATABASE"`
}

type xmlDHCPTop struct {
	AssociatedPorts struct {
		Ports []struct {
			Name       string `xml:"NAME"`
			DHCPServer struct {
				Enabled string `xml:"ENABLED"`
				Pools   struct {
					Pool []struct {
						Name          string `xml:"NAME"`
						Network       string `xml:"NETWORK"`
						Mask          string `xml:"MASK"`
						DefaultRouter string `xml:"DEFAULT_ROUTER"`
						StartIP       string `xml:"START_IP"`
						EndIP         string `xml:"END_IP"`
						DNSServer     string `xml:"DNS_SERVER"`
						MaxUsers      int    `xml:"MAX_USERS"`
						DomainName    string `xml:"DOMAIN_NAME"`
					} `xml:"POOL"`
				} `xml:"POOLS"`
			} `xml:"DHCP_SERVER"`
		} `xml:"ASSOCIATED_PORT"`
	} `xml:"ASSOCIATED_PORTS"`
}

type xmlFTPServer struct {
	Enabled string `xml:"ENABLED"`
	Manager struct {
		Accounts []struct {
			Username    string `xml:"USERNAME"`
			Permissions string `xml:"PERMISSIONS"`
		} `xml:"ACCOUNT"`
	} `xml:"USER_ACCOUNT_MNGR"`
}

type xmlEmailBlock struct {
	SMTPEnabled string         `xml:"SMTP_ENABLED"`
	POP3Enabled string         `xml:"POP3_ENABLED"`
	SMTPDomain  string         `xml:"SMTP_DOMAIN"`
	Any         []xmlAnyScalar `xml:",any"`
}

type xmlAnyScalar struct {
	XMLName xml.Name
	Value   string `xml:",chardata"`
}

type xmlType struct {
	Text  string `xml:",chardata"`
	Model string `xml:"model,attr"`
}

type xmlConfig struct {
	Lines []string `xml:"LINE"`
}

type xmlLink struct {
	Type  string    `xml:"TYPE"`
	Cable *xmlCable `xml:"CABLE"`
}

type xmlCable struct {
	From  string   `xml:"FROM"`
	To    string   `xml:"TO"`
	Ports []string `xml:"PORT"`
}

// Parse extracts devices and links from a decoded Packet Tracer XML document.
func Parse(data []byte) (*Document, error) {
	var root xmlDocument
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("topology: parse XML: %w", err)
	}
	if root.Network == nil {
		return nil, ErrNoNetwork
	}

	doc := &Document{Root: root.XMLName.Local}
	byRef := make(map[string]string, len(root.Network.Devices.Device))

	for _, xd := range root.Network.Devices.Device {
		if xd.Engine == nil {
			continue
		}
		engine := xd.Engine
		dev := Device{
			Name:          strings.TrimSpace(engine.Name),
			Type:          strings.TrimSpace(engine.Type.Text),
			Model:         engine.Type.Model,
			Ref:           strings.TrimSpace(engine.SaveRefID),
			Modules:       extractHardwareModules(engine.Modules),
			RunningConfig: configLines(engine.RunningConfig),
			StartupConfig: configLines(engine.StartupConfig),
		}
		if dev.Name == "" {
			dev.Name = "device"
		}
		if isHostDeviceType(dev.Type) {
			dev.HostConfig = extractHostConfig(dev, engine)
		}
		if isServerDeviceType(dev.Type) {
			dev.ServerServices = extractServerServices(dev, engine)
		}
		dev.WirelessConfig = extractWirelessConfig(dev, engine)
		dev.IoTConfig = extractIoTConfig(dev, engine)
		doc.Devices = append(doc.Devices, dev)
		if id := refID(dev.Ref); id != "" {
			byRef[id] = dev.Name
		}
	}

	for _, xl := range root.Network.Links.Link {
		if xl.Cable == nil {
			continue
		}
		doc.Links = append(doc.Links, Link{
			LinkType: strings.TrimSpace(xl.Type),
			From:     endpoint(xl.Cable.From, xl.Cable.Ports, 0, byRef),
			To:       endpoint(xl.Cable.To, xl.Cable.Ports, 1, byRef),
		})
	}

	return doc, nil
}

func configLines(cfg *xmlConfig) []string {
	if cfg == nil {
		return nil
	}
	return cfg.Lines
}

func refID(ref string) string {
	if i := strings.LastIndex(ref, ":"); i >= 0 {
		return ref[i+1:]
	}
	return ref
}

func endpoint(ref string, ports []string, index int, byRef map[string]string) Endpoint {
	endpoint := Endpoint{}
	if match := refPattern.FindStringSubmatch(ref); match != nil {
		id := match[1]
		if name, ok := byRef[id]; ok {
			endpoint.Name = name
		} else {
			endpoint.Name = fallbackName(id)
		}
	}
	if index < len(ports) {
		endpoint.Port = ports[index]
	}
	return endpoint
}

func fallbackName(id string) string {
	if len(id) <= 8 {
		return id
	}
	return id[len(id)-8:]
}
