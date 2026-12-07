package topology

import (
	"fmt"
	"strings"
)

// HardwareModule describes an installed physical module or interface card.
type HardwareModule struct {
	Slot     string `json:"slot"`
	SlotType string `json:"slot_type,omitempty"`
	Model    string `json:"model"`
	Ports    int    `json:"ports,omitempty"`
}

func extractHardwareModules(modules []xmlModule) []HardwareModule {
	var out []HardwareModule
	for i, mod := range modules {
		collectHardwareModules(mod, fmt.Sprintf("%d", i), "", &out)
	}
	return out
}

func collectHardwareModules(mod xmlModule, slotPath, slotType string, out *[]HardwareModule) {
	model := strings.TrimSpace(mod.Model)
	if model != "" {
		*out = append(*out, HardwareModule{
			Slot:     slotPath,
			SlotType: strings.TrimSpace(slotType),
			Model:    model,
			Ports:    len(mod.Ports),
		})
	}
	for i, nested := range mod.Modules {
		collectHardwareModules(nested, fmt.Sprintf("%s/%d", slotPath, i), slotType, out)
	}
	for i, slot := range mod.Slots {
		nextPath := fmt.Sprintf("%s/%d", slotPath, i)
		sType := strings.TrimSpace(slot.Type)
		for _, nested := range slot.Modules {
			collectHardwareModules(nested, nextPath, sType, out)
		}
	}
}

func moduleDiffLines(modules []HardwareModule) []string {
	if len(modules) == 0 {
		return nil
	}
	lines := make([]string, 0, len(modules))
	for _, m := range modules {
		lines = append(lines, fmt.Sprintf("module %s slot=%s ports=%d", m.Model, m.Slot, m.Ports))
	}
	return lines
}
