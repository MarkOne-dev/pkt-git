package topology

import (
	"bytes"
	"strings"
	"testing"
)

func TestDiffDetectsTopologyAndConfigChanges(t *testing.T) {
	before := &Document{
		Devices: []Device{
			{
				Name:          "R1",
				Type:          "Router",
				Model:         "ISR4321",
				RunningConfig: []string{"hostname R1", "interface GigabitEthernet0/0", " ip address 10.0.0.1 255.255.255.0", " shutdown"},
			},
			{
				Name:  "PC1",
				Type:  "Pc",
				Model: "PC-PT",
			},
		},
		Links: []Link{
			{
				LinkType: "eCopper",
				From:     Endpoint{Name: "R1", Port: "GigabitEthernet0/0"},
				To:       Endpoint{Name: "PC1", Port: "FastEthernet0"},
			},
		},
	}

	after := &Document{
		Devices: []Device{
			{
				Name:          "R1",
				Type:          "Router",
				Model:         "ISR4321",
				RunningConfig: []string{"hostname R1", "interface GigabitEthernet0/0", " ip address 10.0.0.2 255.255.255.0", " no shutdown", "ip route 0.0.0.0 0.0.0.0 10.0.0.254"},
			},
			{
				Name:  "SW1",
				Type:  "Switch",
				Model: "2960-24TT",
			},
		},
		Links: []Link{
			{
				LinkType: "eCopper",
				From:     Endpoint{Name: "R1", Port: "GigabitEthernet0/0"},
				To:       Endpoint{Name: "SW1", Port: "FastEthernet0/1"},
			},
		},
	}

	report := Diff(before, after)
	if report.IsEmpty() {
		t.Fatal("expected non-empty diff report")
	}

	var buf bytes.Buffer
	report.Format(&buf, DiffOptions{})
	out := buf.String()
	for _, want := range []string{
		"+ device SW1",
		"- device PC1",
		"+ link R1:GigabitEthernet0/0 <-> SW1:FastEthernet0/1",
		"- link R1:GigabitEthernet0/0 <-> PC1:FastEthernet0",
		"~ R1 (Router)",
		"-  ip address 10.0.0.1 255.255.255.0",
		"+  ip address 10.0.0.2 255.255.255.0",
		"+ ip route 0.0.0.0 0.0.0.0 10.0.0.254",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}

	summary := report.Summary()
	if !strings.Contains(summary, "add SW1") || !strings.Contains(summary, "remove PC1") || !strings.Contains(summary, "update R1") {
		t.Fatalf("unexpected summary: %q", summary)
	}

	// TopologyOnly omits config lines.
	buf.Reset()
	report.Format(&buf, DiffOptions{TopologyOnly: true})
	if strings.Contains(buf.String(), "Device Configuration Changes:") {
		t.Fatalf("TopologyOnly should omit config section:\n%s", buf.String())
	}

	// ConfigsOnly omits topology lines.
	buf.Reset()
	report.Format(&buf, DiffOptions{ConfigsOnly: true})
	if strings.Contains(buf.String(), "Topology Changes:") {
		t.Fatalf("ConfigsOnly should omit topology section:\n%s", buf.String())
	}
}
