package xmledit

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
)

var (
	// ErrNoHostPort reports a device without an editable host PORT element.
	ErrNoHostPort = errors.New("xmledit: device has no editable host port")
)

type spanEdit struct {
	start       int
	end         int
	replacement string
}

type tagSpan struct {
	tag   string
	start int
	end   int
}

// SetHostIP updates static IPv4 settings (IP, subnet, optional gateway and DNS)
// on the first host PORT of deviceName using byte-offset span edits.
func SetHostIP(data []byte, deviceName, ip, subnet, gateway, dns string) ([]byte, error) {
	if net.ParseIP(ip).To4() == nil {
		return nil, fmt.Errorf("xmledit: invalid IPv4 address %q", ip)
	}
	if net.ParseIP(subnet).To4() == nil {
		return nil, fmt.Errorf("xmledit: invalid subnet mask %q", subnet)
	}
	if gateway != "" && net.ParseIP(gateway).To4() == nil {
		return nil, fmt.Errorf("xmledit: invalid gateway address %q", gateway)
	}
	if dns != "" && net.ParseIP(dns).To4() == nil {
		return nil, fmt.Errorf("xmledit: invalid DNS address %q", dns)
	}

	idx, err := BuildIndex(data)
	if err != nil {
		return nil, err
	}
	dev, err := idx.FindDevice(deviceName)
	if err != nil {
		return nil, err
	}

	spans, err := findHostSpans(data, dev.Start, dev.End)
	if err != nil {
		return nil, err
	}

	var edits []spanEdit
	addTag := func(tag, val string) {
		if sp, ok := spans[tag]; ok {
			edits = append(edits, spanEdit{
				start:       sp.start,
				end:         sp.end,
				replacement: formatTag(tag, val),
			})
		}
	}

	addTag("IP", ip)
	addTag("SUBNET", subnet)
	addTag("PORT_DHCP_ENABLE", "false")
	if gateway != "" {
		addTag("PORT_GATEWAY", gateway)
		addTag("GATEWAY", gateway)
	}
	if dns != "" {
		addTag("PORT_DNS", dns)
		addTag("DNS_SERVER_IP", dns)
	}

	return applySpanEdits(data, edits), nil
}

// SetHostDHCP enables DHCP on the first host PORT of deviceName and clears
// static IP/subnet/gateway fields.
func SetHostDHCP(data []byte, deviceName string) ([]byte, error) {
	idx, err := BuildIndex(data)
	if err != nil {
		return nil, err
	}
	dev, err := idx.FindDevice(deviceName)
	if err != nil {
		return nil, err
	}

	spans, err := findHostSpans(data, dev.Start, dev.End)
	if err != nil {
		return nil, err
	}

	var edits []spanEdit
	addTag := func(tag, val string) {
		if sp, ok := spans[tag]; ok {
			edits = append(edits, spanEdit{
				start:       sp.start,
				end:         sp.end,
				replacement: formatTag(tag, val),
			})
		}
	}

	addTag("PORT_DHCP_ENABLE", "true")
	addTag("IP", "")
	addTag("SUBNET", "")
	addTag("PORT_GATEWAY", "")
	addTag("GATEWAY", "")

	return applySpanEdits(data, edits), nil
}

func findHostSpans(data []byte, devStart, devEnd int) (map[string]tagSpan, error) {
	slice := data[devStart:devEnd]
	decoder := xml.NewDecoder(bytes.NewReader(slice))

	spans := make(map[string]tagSpan)
	var stack []string
	type openTag struct {
		name  string
		start int
	}
	var active *openTag
	portCaptured := false
	inFirstPort := false
	var prev int64

	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("xmledit: parse host XML: %w", err)
		}
		end := int(decoder.InputOffset())

		switch t := tok.(type) {
		case xml.StartElement:
			parent := ""
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			stack = append(stack, t.Name.Local)

			if t.Name.Local == "PORT" && parent == "MODULE" && !portCaptured {
				inFirstPort = true
			} else if inFirstPort && parent == "PORT" {
				switch t.Name.Local {
				case "IP", "SUBNET", "PORT_GATEWAY", "PORT_DNS", "PORT_DHCP_ENABLE":
					active = &openTag{name: t.Name.Local, start: devStart + int(prev)}
				}
			} else if t.Name.Local == "GATEWAY" && parent == "ENGINE" {
				active = &openTag{name: "GATEWAY", start: devStart + int(prev)}
			} else if t.Name.Local == "SERVER_IP" && parent == "DNS_CLIENT" {
				active = &openTag{name: "DNS_SERVER_IP", start: devStart + int(prev)}
			}

		case xml.EndElement:
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
			if active != nil && (t.Name.Local == active.name || (active.name == "DNS_SERVER_IP" && t.Name.Local == "SERVER_IP")) {
				spans[active.name] = tagSpan{
					tag:   active.name,
					start: active.start,
					end:   devStart + end,
				}
				active = nil
			}
			if t.Name.Local == "PORT" && inFirstPort {
				inFirstPort = false
				portCaptured = true
			}
		}
		prev = decoder.InputOffset()
	}

	if _, ok := spans["IP"]; !ok {
		return nil, ErrNoHostPort
	}
	return spans, nil
}

func formatTag(tag, val string) string {
	xmlTag := tag
	if tag == "DNS_SERVER_IP" {
		xmlTag = "SERVER_IP"
	}
	if val == "" {
		return fmt.Sprintf("<%s/>", xmlTag)
	}
	return fmt.Sprintf("<%s>%s</%s>", xmlTag, val, xmlTag)
}

func applySpanEdits(data []byte, edits []spanEdit) []byte {
	sort.Slice(edits, func(i, j int) bool {
		return edits[i].start > edits[j].start
	})
	out := append([]byte(nil), data...)
	for _, e := range edits {
		next := make([]byte, 0, len(out)-(e.end-e.start)+len(e.replacement))
		next = append(next, out[:e.start]...)
		next = append(next, e.replacement...)
		next = append(next, out[e.end:]...)
		out = next
	}
	return out
}
