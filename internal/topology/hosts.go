package topology

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// HostPort describes a network interface on a PC, Laptop, or Server.
type HostPort struct {
	Model          string `json:"model,omitempty"`
	PortType       string `json:"port_type,omitempty"`
	MACAddress     string `json:"mac_address,omitempty"`
	IP             string `json:"ip,omitempty"`
	Subnet         string `json:"subnet,omitempty"`
	Gateway        string `json:"gateway,omitempty"`
	DNS            string `json:"dns,omitempty"`
	DHCPEnabled    bool   `json:"dhcp_enabled"`
	IPv6Enabled    bool   `json:"ipv6_enabled,omitempty"`
	IPv6Autoconfig bool   `json:"ipv6_autoconfig,omitempty"`
}

// HostConfig holds desktop IP/networking configuration for a PC, Laptop, or Server.
type HostConfig struct {
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Model     string     `json:"model,omitempty"`
	Gateway   string     `json:"gateway,omitempty"`
	DNSServer string     `json:"dns_server,omitempty"`
	Ports     []HostPort `json:"ports,omitempty"`
}

// JSON renders HostConfig as deterministic indented JSON.
func (h HostConfig) JSON() ([]byte, error) {
	return marshalIndentedJSON("host", h)
}

// DNSRecord describes one DNS resource record on a Packet Tracer Server.
type DNSRecord struct {
	Type      string `json:"type"`
	Name      string `json:"name"`
	TTL       string `json:"ttl,omitempty"`
	IPAddress string `json:"ip_address"`
}

// DNSServiceConfig describes the DNS server state on a Server-PT.
type DNSServiceConfig struct {
	Enabled bool        `json:"enabled"`
	Records []DNSRecord `json:"records,omitempty"`
}

// DHCPPool describes one IPv4 DHCP pool on a Server-PT.
type DHCPPool struct {
	Name          string `json:"name"`
	Network       string `json:"network,omitempty"`
	Mask          string `json:"mask,omitempty"`
	DefaultRouter string `json:"default_router,omitempty"`
	StartIP       string `json:"start_ip,omitempty"`
	EndIP         string `json:"end_ip,omitempty"`
	DNSServer     string `json:"dns_server,omitempty"`
	MaxUsers      int    `json:"max_users,omitempty"`
	DomainName    string `json:"domain_name,omitempty"`
}

// DHCPPortConfig describes DHCP server settings bound to a server port.
type DHCPPortConfig struct {
	PortName string     `json:"port_name"`
	Enabled  bool       `json:"enabled"`
	Pools    []DHCPPool `json:"pools,omitempty"`
}

// DHCPServiceConfig describes all DHCP server bindings on a Server-PT.
type DHCPServiceConfig struct {
	Ports []DHCPPortConfig `json:"ports,omitempty"`
}

// HTTPServiceConfig describes HTTP/HTTPS service flags on a Server-PT.
type HTTPServiceConfig struct {
	Enabled      bool `json:"enabled"`
	HTTPSEnabled bool `json:"https_enabled"`
}

// FTPAccount describes a configured FTP user without exposing passwords.
type FTPAccount struct {
	Username    string `json:"username"`
	Permissions string `json:"permissions,omitempty"`
}

// FTPServiceConfig describes FTP service settings on a Server-PT.
type FTPServiceConfig struct {
	Enabled  bool         `json:"enabled"`
	Accounts []FTPAccount `json:"accounts,omitempty"`
}

// EmailServiceConfig describes SMTP/POP3 service settings on a Server-PT.
type EmailServiceConfig struct {
	SMTPEnabled bool     `json:"smtp_enabled"`
	POP3Enabled bool     `json:"pop3_enabled"`
	Domain      string   `json:"domain,omitempty"`
	Users       []string `json:"users,omitempty"`
}

// ServerServices captures network services configured on a Packet Tracer Server.
type ServerServices struct {
	Name          string             `json:"name"`
	Model         string             `json:"model,omitempty"`
	HTTP          HTTPServiceConfig  `json:"http"`
	DNS           DNSServiceConfig   `json:"dns"`
	DHCP          DHCPServiceConfig  `json:"dhcp"`
	FTP           FTPServiceConfig   `json:"ftp"`
	Email         EmailServiceConfig `json:"email"`
	NTPEnabled    bool               `json:"ntp_enabled"`
	SyslogEnabled bool               `json:"syslog_enabled"`
	ACSEnabled    bool               `json:"acs_enabled"`
}

// JSON renders ServerServices as deterministic indented JSON.
func (s ServerServices) JSON() ([]byte, error) {
	return marshalIndentedJSON("services", s)
}

func marshalIndentedJSON(kind string, v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("topology: encode %s: %w", kind, err)
	}
	return append(bytes.TrimSuffix(buf.Bytes(), []byte("\n")), '\n'), nil
}

// HostFileName returns the snapshot/hosts filename for a device.
func HostFileName(device Device) string {
	return SanitizeName(device.Name) + ".json"
}

// ServiceFileName returns the snapshot/services filename for a server device.
func ServiceFileName(device Device) string {
	return SanitizeName(device.Name) + ".json"
}

func isHostDeviceType(devType string) bool {
	switch strings.ToLower(strings.TrimSpace(devType)) {
	case "pc", "laptop", "server":
		return true
	default:
		return false
	}
}

func isServerDeviceType(devType string) bool {
	return strings.EqualFold(strings.TrimSpace(devType), "server")
}

func extractHostConfig(dev Device, engine *xmlEngine) *HostConfig {
	dnsServer := ""
	if engine.DNSClient != nil {
		dnsServer = strings.TrimSpace(engine.DNSClient.ServerIP)
	}
	var ports []HostPort
	for _, mod := range engine.Modules {
		collectModulePorts(mod, &ports)
	}
	return &HostConfig{
		Name:      dev.Name,
		Type:      dev.Type,
		Model:     dev.Model,
		Gateway:   strings.TrimSpace(engine.Gateway),
		DNSServer: dnsServer,
		Ports:     ports,
	}
}

func collectModulePorts(mod xmlModule, out *[]HostPort) {
	model := strings.TrimSpace(mod.Model)
	for _, p := range mod.Ports {
		*out = append(*out, HostPort{
			Model:          model,
			PortType:       strings.TrimSpace(p.Type),
			MACAddress:     strings.TrimSpace(p.MACAddress),
			IP:             strings.TrimSpace(p.IP),
			Subnet:         strings.TrimSpace(p.Subnet),
			Gateway:        strings.TrimSpace(p.Gateway),
			DNS:            strings.TrimSpace(p.DNS),
			DHCPEnabled:    parseBoolFlag(p.DHCPEnabled),
			IPv6Enabled:    parseBoolFlag(p.IPv6Enabled),
			IPv6Autoconfig: parseBoolFlag(p.IPv6Autoconfig),
		})
	}
	for _, nested := range mod.Modules {
		collectModulePorts(nested, out)
	}
	for _, slot := range mod.Slots {
		for _, nested := range slot.Modules {
			collectModulePorts(nested, out)
		}
	}
}

func extractServerServices(dev Device, engine *xmlEngine) *ServerServices {
	svc := &ServerServices{
		Name:  dev.Name,
		Model: dev.Model,
	}
	if engine.HTTPServer != nil {
		svc.HTTP.Enabled = parseBoolFlag(engine.HTTPServer.Enabled)
	}
	if engine.HTTPSServer != nil {
		svc.HTTP.HTTPSEnabled = parseBoolFlag(engine.HTTPSServer.HTTPSEnabled)
	}
	if engine.DNSServer != nil {
		svc.DNS.Enabled = parseBoolFlag(engine.DNSServer.Enabled)
		for _, r := range engine.DNSServer.DB.Records {
			svc.DNS.Records = append(svc.DNS.Records, DNSRecord{
				Type:      strings.TrimSpace(r.Type),
				Name:      strings.TrimSpace(r.Name),
				TTL:       strings.TrimSpace(r.TTL),
				IPAddress: strings.TrimSpace(r.IPAddress),
			})
		}
	}
	if engine.DHCPServers != nil {
		for _, ap := range engine.DHCPServers.AssociatedPorts.Ports {
			portCfg := DHCPPortConfig{
				PortName: strings.TrimSpace(ap.Name),
				Enabled:  parseBoolFlag(ap.DHCPServer.Enabled),
			}
			for _, pool := range ap.DHCPServer.Pools.Pool {
				portCfg.Pools = append(portCfg.Pools, DHCPPool{
					Name:          strings.TrimSpace(pool.Name),
					Network:       strings.TrimSpace(pool.Network),
					Mask:          strings.TrimSpace(pool.Mask),
					DefaultRouter: strings.TrimSpace(pool.DefaultRouter),
					StartIP:       strings.TrimSpace(pool.StartIP),
					EndIP:         strings.TrimSpace(pool.EndIP),
					DNSServer:     strings.TrimSpace(pool.DNSServer),
					MaxUsers:      pool.MaxUsers,
					DomainName:    strings.TrimSpace(pool.DomainName),
				})
			}
			svc.DHCP.Ports = append(svc.DHCP.Ports, portCfg)
		}
	}
	if engine.FTPServer != nil {
		svc.FTP.Enabled = parseBoolFlag(engine.FTPServer.Enabled)
		for _, acc := range engine.FTPServer.Manager.Accounts {
			svc.FTP.Accounts = append(svc.FTP.Accounts, FTPAccount{
				Username:    strings.TrimSpace(acc.Username),
				Permissions: strings.TrimSpace(acc.Permissions),
			})
		}
	}
	if engine.NTPServer != nil {
		svc.NTPEnabled = parseBoolFlag(engine.NTPServer.Enabled)
	}
	if engine.SyslogServer != nil {
		svc.SyslogEnabled = parseBoolFlag(engine.SyslogServer.Enabled)
	}
	if engine.ACSServer != nil {
		svc.ACSEnabled = parseBoolFlag(engine.ACSServer.Enabled)
	}
	if engine.EmailServer != nil {
		svc.Email.SMTPEnabled = parseBoolFlag(engine.EmailServer.SMTPEnabled)
		svc.Email.POP3Enabled = parseBoolFlag(engine.EmailServer.POP3Enabled)
		svc.Email.Domain = strings.TrimSpace(engine.EmailServer.SMTPDomain)
		for _, item := range engine.EmailServer.Any {
			if strings.HasPrefix(item.XMLName.Local, "USER") && isDigits(strings.TrimPrefix(item.XMLName.Local, "USER")) {
				if u := strings.TrimSpace(item.Value); u != "" {
					svc.Email.Users = append(svc.Email.Users, u)
				}
			}
		}
	}
	return svc
}

func parseBoolFlag(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
