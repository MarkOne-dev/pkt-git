package topology

import (
	"fmt"
	"strings"
)

// WirelessProfile describes radio, SSID, and security metadata without secrets.
type WirelessProfile struct {
	SSID          string `json:"ssid,omitempty"`
	NetworkMode   string `json:"network_mode,omitempty"`
	AuthType      string `json:"auth_type,omitempty"`
	EncryptType   string `json:"encrypt_type,omitempty"`
	RadioBand     string `json:"radio_band,omitempty"`
	Channel       string `json:"channel,omitempty"`
	Channel5GHz   string `json:"channel_5ghz,omitempty"`
	CoverageRange string `json:"coverage_range,omitempty"`
	VLAN          string `json:"vlan,omitempty"`
}

// WirelessConfig captures AP/WLC/Router or wireless client settings for a device.
type WirelessConfig struct {
	Name   string           `json:"name"`
	Type   string           `json:"type"`
	Model  string           `json:"model,omitempty"`
	Role   string           `json:"role"`
	Server *WirelessProfile `json:"server,omitempty"`
	Client *WirelessProfile `json:"client,omitempty"`
}

// JSON renders WirelessConfig as deterministic indented JSON.
func (w WirelessConfig) JSON() ([]byte, error) {
	return marshalIndentedJSON("wireless", w)
}

// WirelessFileName returns the snapshot/wireless filename for a device.
func WirelessFileName(device Device) string {
	return SanitizeName(device.Name) + ".json"
}

func extractWirelessConfig(dev Device, engine *xmlEngine) *WirelessConfig {
	var serverProf *WirelessProfile
	if engine.WirelessServer != nil {
		c := engine.WirelessServer.Common
		ch, ch5, cov := wirelessRadioFromModules(engine.Modules)
		if ch == "" {
			ch = strings.TrimSpace(c.StandardChannel)
		}
		if ch5 == "" {
			ch5 = strings.TrimSpace(c.StandardChannel5G)
		}
		serverProf = &WirelessProfile{
			SSID:          strings.TrimSpace(c.SSID),
			NetworkMode:   strings.TrimSpace(c.NetworkMode),
			AuthType:      strings.TrimSpace(c.AuthenType),
			EncryptType:   strings.TrimSpace(c.EncryptType),
			RadioBand:     strings.TrimSpace(c.RadioBand),
			Channel:       ch,
			Channel5GHz:   ch5,
			CoverageRange: cov,
		}
	}

	var clientProf *WirelessProfile
	if engine.WirelessClient != nil && hasWirelessNIC(engine.Modules) {
		p := engine.WirelessClient.CurrentProfile.Profile
		c := engine.WirelessClient.Common
		ssid := strings.TrimSpace(p.SSID)
		if ssid == "" {
			ssid = strings.TrimSpace(c.SSID)
		}
		clientProf = &WirelessProfile{
			SSID:        ssid,
			NetworkMode: strings.TrimSpace(c.NetworkMode),
			AuthType:    strings.TrimSpace(p.AuthenType),
			EncryptType: strings.TrimSpace(p.EncryptType),
			RadioBand:   strings.TrimSpace(p.RadioBand),
			Channel:     strings.TrimSpace(p.Channel),
			VLAN:        strings.TrimSpace(p.VLAN),
		}
	}

	if serverProf == nil && clientProf == nil {
		return nil
	}

	role := "client"
	if serverProf != nil {
		role = "ap"
		if strings.Contains(strings.ToLower(dev.Type), "wlc") || strings.Contains(strings.ToLower(dev.Model), "wlc") {
			role = "wlc"
		} else if strings.Contains(strings.ToLower(dev.Type), "router") || strings.Contains(strings.ToLower(dev.Type), "gateway") {
			role = "wireless-router"
		}
	}

	return &WirelessConfig{
		Name:   dev.Name,
		Type:   dev.Type,
		Model:  dev.Model,
		Role:   role,
		Server: serverProf,
		Client: clientProf,
	}
}

func wirelessRadioFromModules(modules []xmlModule) (channel, channel5GHz, coverageRange string) {
	for _, mod := range modules {
		for _, p := range mod.Ports {
			if strings.Contains(strings.ToLower(p.Type), "wireless") {
				return strings.TrimSpace(p.Channel), strings.TrimSpace(p.Channel5GHz), strings.TrimSpace(p.CoverageRange)
			}
		}
		if ch, ch5, cov := wirelessRadioFromModules(mod.Modules); ch != "" || ch5 != "" || cov != "" {
			return ch, ch5, cov
		}
		for _, slot := range mod.Slots {
			if ch, ch5, cov := wirelessRadioFromModules(slot.Modules); ch != "" || ch5 != "" || cov != "" {
				return ch, ch5, cov
			}
		}
	}
	return "", "", ""
}

func hasWirelessNIC(modules []xmlModule) bool {
	for _, mod := range modules {
		for _, p := range mod.Ports {
			if strings.Contains(strings.ToLower(p.Type), "wireless") {
				return true
			}
		}
		if hasWirelessNIC(mod.Modules) {
			return true
		}
		for _, slot := range mod.Slots {
			if hasWirelessNIC(slot.Modules) {
				return true
			}
		}
	}
	return false
}

func wirelessDiffLines(w *WirelessConfig) []string {
	if w == nil {
		return nil
	}
	var lines []string
	if w.Server != nil {
		lines = append(lines, fmt.Sprintf("wireless %s ssid=%s auth=%s enc=%s ch=%s range=%s",
			w.Role, w.Server.SSID, w.Server.AuthType, w.Server.EncryptType, w.Server.Channel, w.Server.CoverageRange))
	}
	if w.Client != nil {
		lines = append(lines, fmt.Sprintf("wireless client ssid=%s auth=%s enc=%s vlan=%s",
			w.Client.SSID, w.Client.AuthType, w.Client.EncryptType, w.Client.VLAN))
	}
	return lines
}
