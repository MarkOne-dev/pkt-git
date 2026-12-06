package topology

import (
	"encoding/xml"
	"fmt"
)

// ValidateStructure checks that a decoded Packet Tracer XML document has a
// valid NETWORK element, no orphan link endpoints, and no duplicate port bindings.
func ValidateStructure(data []byte) error {
	var root xmlDocument
	if err := xml.Unmarshal(data, &root); err != nil {
		return fmt.Errorf("topology: parse XML: %w", err)
	}
	if root.Network == nil {
		return ErrNoNetwork
	}

	byRef := make(map[string]string, len(root.Network.Devices.Device))
	for _, xd := range root.Network.Devices.Device {
		if xd.Engine == nil {
			continue
		}
		name := xd.Engine.Name
		if id := refID(xd.Engine.SaveRefID); id != "" {
			byRef[id] = name
		}
	}

	usedPorts := make(map[string]string)
	for i, xl := range root.Network.Links.Link {
		if xl.Cable == nil {
			continue
		}
		endpoints := []struct {
			raw string
			idx int
		}{
			{xl.Cable.From, 0},
			{xl.Cable.To, 1},
		}
		for _, ep := range endpoints {
			match := refPattern.FindStringSubmatch(ep.raw)
			if match == nil {
				return fmt.Errorf("topology: link #%d has invalid device reference %q", i+1, ep.raw)
			}
			id := match[1]
			devName, ok := byRef[id]
			if !ok {
				return fmt.Errorf("topology: link #%d references missing device %q", i+1, ep.raw)
			}
			if ep.idx < len(xl.Cable.Ports) && xl.Cable.Ports[ep.idx] != "" {
				portKey := devName + ":" + xl.Cable.Ports[ep.idx]
				if prev, exists := usedPorts[portKey]; exists {
					return fmt.Errorf("topology: port %s is connected multiple times (%s and link #%d)", portKey, prev, i+1)
				}
				usedPorts[portKey] = fmt.Sprintf("link #%d", i+1)
			}
		}
	}

	return nil
}
