package topology

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
)

// IoTScript describes an embedded Python, JavaScript, or logic script on an
// IoT/MCU/SBC/PLC device.
type IoTScript struct {
	Name     string `json:"name"`
	Language string `json:"language,omitempty"`
	Content  string `json:"-"`
	Lines    int    `json:"lines"`
}

// IoTConfig captures IoT/OT registration and embedded script metadata.
type IoTConfig struct {
	Name               string      `json:"name"`
	Type               string      `json:"type"`
	Model              string      `json:"model,omitempty"`
	Category           string      `json:"category"`
	RegistrationServer string      `json:"registration_server,omitempty"`
	Scripts            []IoTScript `json:"scripts,omitempty"`
}

// JSON renders IoTConfig as deterministic indented JSON.
func (c IoTConfig) JSON() ([]byte, error) {
	return marshalIndentedJSON("iot", c)
}

// IoTFileName returns the snapshot/iot filename for a device.
func IoTFileName(device Device) string {
	return SanitizeName(device.Name) + ".json"
}

// ScriptFileName returns the snapshot/scripts filename for a device script.
func ScriptFileName(device Device, scriptName string) string {
	base := SanitizeName(filepath.Base(scriptName))
	if !strings.Contains(base, ".") {
		base += ".txt"
	}
	return SanitizeName(device.Name) + "_" + base
}

func extractIoTConfig(dev Device, engine *xmlEngine) *IoTConfig {
	category := classifyIoTCategory(dev.Type, dev.Model)
	var scripts []IoTScript

	if engine.Programming != nil {
		for _, proj := range engine.Programming.Projects.Project {
			for _, f := range proj.Files.File {
				name := strings.TrimSpace(f.Name)
				if name == "" {
					continue
				}
				content := normalizeScriptContent(f.Content)
				scripts = append(scripts, IoTScript{
					Name:     name,
					Language: detectScriptLanguage(name, f.Language),
					Content:  content,
					Lines:    countNonEmptyLines(content),
				})
			}
		}
		for _, sc := range engine.Programming.Scripts.Script {
			name := strings.TrimSpace(sc.Name)
			if name == "" {
				name = "main.js"
			}
			content := normalizeScriptContent(sc.Content)
			scripts = append(scripts, IoTScript{
				Name:     name,
				Language: detectScriptLanguage(name, sc.Language),
				Content:  content,
				Lines:    countNonEmptyLines(content),
			})
		}
	}

	regServer := ""
	if engine.IoTProperties != nil {
		regServer = strings.TrimSpace(engine.IoTProperties.ServerRegistration.ServerIP)
	}
	if regServer == "" && engine.IOEClient != nil {
		regServer = strings.TrimSpace(engine.IOEClient.ServerIP)
	}

	if category == "" && len(scripts) == 0 && regServer == "" {
		return nil
	}
	if category == "" {
		category = "iot-device"
	}

	return &IoTConfig{
		Name:               dev.Name,
		Type:               dev.Type,
		Model:              dev.Model,
		Category:           category,
		RegistrationServer: regServer,
		Scripts:            scripts,
	}
}

func classifyIoTCategory(devType, model string) string {
	combined := strings.ToLower(devType + " " + model)
	switch {
	case strings.Contains(combined, "mcu"):
		return "mcu"
	case strings.Contains(combined, "sbc"):
		return "sbc"
	case strings.Contains(combined, "plc"):
		return "plc"
	case strings.Contains(combined, "isa-3000") || strings.Contains(combined, "historian") || strings.Contains(combined, "hmi"):
		return "ot"
	case strings.Contains(combined, "iot") || strings.Contains(combined, "sensor") || strings.Contains(combined, "actuator"):
		return "iot-device"
	default:
		return ""
	}
}

func detectScriptLanguage(name, explicit string) string {
	if s := strings.ToLower(strings.TrimSpace(explicit)); s != "" {
		return s
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".py":
		return "python"
	case ".js":
		return "javascript"
	default:
		return "text"
	}
}

func normalizeScriptContent(raw string) string {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.Trim(s, "\n")
	if s == "" {
		return ""
	}
	return s + "\n"
}

func countNonEmptyLines(s string) int {
	if s == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1
}

func iotDiffLines(c *IoTConfig) []string {
	if c == nil {
		return nil
	}
	var lines []string
	if c.RegistrationServer != "" {
		lines = append(lines, "iot registration "+c.RegistrationServer)
	}
	for _, s := range c.Scripts {
		sum := sha256.Sum256([]byte(s.Content))
		lines = append(lines, fmt.Sprintf("iot script %s (%s, %d lines, sha256:%s)",
			s.Name, s.Language, s.Lines, hex.EncodeToString(sum[:4])))
	}
	return lines
}
