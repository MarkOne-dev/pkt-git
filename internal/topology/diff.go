package topology

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

// DiffOptions controls which sections Format prints.
type DiffOptions struct {
	TopologyOnly bool
	ConfigsOnly  bool
}

// DeviceDiff describes configuration changes on an existing device.
type DeviceDiff struct {
	Name         string
	Type         string
	Model        string
	AddedLines   []string
	RemovedLines []string
	Highlights   []string
}

// DiffReport summarizes semantic network differences between two topologies.
type DiffReport struct {
	AddedDevices    []Device
	RemovedDevices  []Device
	AddedLinks      []Link
	RemovedLinks    []Link
	ModifiedDevices []DeviceDiff
}

// IsEmpty reports whether no semantic topology or configuration changes were detected.
func (r DiffReport) IsEmpty() bool {
	return len(r.AddedDevices) == 0 &&
		len(r.RemovedDevices) == 0 &&
		len(r.AddedLinks) == 0 &&
		len(r.RemovedLinks) == 0 &&
		len(r.ModifiedDevices) == 0
}

// Summary returns a concise, commit-friendly description of the detected changes.
func (r DiffReport) Summary() string {
	if r.IsEmpty() {
		return "no network changes detected"
	}
	var parts []string
	if len(r.AddedDevices) > 0 {
		names := make([]string, 0, len(r.AddedDevices))
		for _, d := range r.AddedDevices {
			names = append(names, d.Name)
		}
		parts = append(parts, "add "+strings.Join(names, ", "))
	}
	if len(r.RemovedDevices) > 0 {
		names := make([]string, 0, len(r.RemovedDevices))
		for _, d := range r.RemovedDevices {
			names = append(names, d.Name)
		}
		parts = append(parts, "remove "+strings.Join(names, ", "))
	}
	if len(r.AddedLinks) > 0 {
		parts = append(parts, fmt.Sprintf("add %d link(s)", len(r.AddedLinks)))
	}
	if len(r.RemovedLinks) > 0 {
		parts = append(parts, fmt.Sprintf("remove %d link(s)", len(r.RemovedLinks)))
	}
	if len(r.ModifiedDevices) > 0 {
		names := make([]string, 0, len(r.ModifiedDevices))
		for _, d := range r.ModifiedDevices {
			if len(d.Highlights) > 0 {
				names = append(names, fmt.Sprintf("%s (%s)", d.Name, strings.Join(d.Highlights, ", ")))
			} else {
				names = append(names, d.Name)
			}
		}
		parts = append(parts, "update "+strings.Join(names, "; "))
	}
	return strings.Join(parts, "; ")
}

// Format writes a human-readable network diff to w, separating topology changes
// from per-device IOS configuration changes.
func (r DiffReport) Format(w io.Writer, opts DiffOptions) {
	if r.IsEmpty() {
		fmt.Fprintln(w, "No network topology or configuration changes.")
		return
	}

	showTopo := !opts.ConfigsOnly
	showConfigs := !opts.TopologyOnly

	if showTopo && (len(r.AddedDevices) > 0 || len(r.RemovedDevices) > 0 || len(r.AddedLinks) > 0 || len(r.RemovedLinks) > 0) {
		fmt.Fprintln(w, "Topology Changes:")
		for _, d := range r.AddedDevices {
			fmt.Fprintf(w, "  + device %s (%s %s)\n", d.Name, d.Type, d.Model)
		}
		for _, d := range r.RemovedDevices {
			fmt.Fprintf(w, "  - device %s (%s %s)\n", d.Name, d.Type, d.Model)
		}
		for _, l := range r.AddedLinks {
			fmt.Fprintf(w, "  + link %s:%s <-> %s:%s (%s)\n", l.From.Name, l.From.Port, l.To.Name, l.To.Port, l.LinkType)
		}
		for _, l := range r.RemovedLinks {
			fmt.Fprintf(w, "  - link %s:%s <-> %s:%s (%s)\n", l.From.Name, l.From.Port, l.To.Name, l.To.Port, l.LinkType)
		}
	}

	if showConfigs && len(r.ModifiedDevices) > 0 {
		if showTopo && (len(r.AddedDevices) > 0 || len(r.RemovedDevices) > 0 || len(r.AddedLinks) > 0 || len(r.RemovedLinks) > 0) {
			fmt.Fprintln(w)
		}
		fmt.Fprintln(w, "Device Configuration Changes:")
		for _, d := range r.ModifiedDevices {
			if len(d.Highlights) > 0 {
				fmt.Fprintf(w, "  ~ %s (%s) [%s]\n", d.Name, d.Type, strings.Join(d.Highlights, ", "))
			} else {
				fmt.Fprintf(w, "  ~ %s (%s)\n", d.Name, d.Type)
			}
			for _, line := range d.RemovedLines {
				fmt.Fprintf(w, "    - %s\n", line)
			}
			for _, line := range d.AddedLines {
				fmt.Fprintf(w, "    + %s\n", line)
			}
		}
	}
}

// Diff computes semantic network differences between before and after Documents.
// Either Document may be nil (treated as an empty topology).
func Diff(before, after *Document) DiffReport {
	var bDevices, aDevices []Device
	var bLinks, aLinks []Link
	if before != nil {
		bDevices = before.Devices
		bLinks = before.Links
	}
	if after != nil {
		aDevices = after.Devices
		aLinks = after.Links
	}

	bMap := make(map[string]Device, len(bDevices))
	for _, d := range bDevices {
		bMap[d.Name] = d
	}
	aMap := make(map[string]Device, len(aDevices))
	for _, d := range aDevices {
		aMap[d.Name] = d
	}

	var report DiffReport
	for _, d := range aDevices {
		if _, ok := bMap[d.Name]; !ok {
			report.AddedDevices = append(report.AddedDevices, d)
		}
	}
	for _, d := range bDevices {
		if _, ok := aMap[d.Name]; !ok {
			report.RemovedDevices = append(report.RemovedDevices, d)
		}
	}

	for _, d := range aDevices {
		prev, ok := bMap[d.Name]
		if !ok {
			continue
		}
		beforeLines := deviceDiffLines(prev)
		afterLines := deviceDiffLines(d)
		removed, added := diffLines(beforeLines, afterLines)
		if len(removed) == 0 && len(added) == 0 {
			continue
		}
		report.ModifiedDevices = append(report.ModifiedDevices, DeviceDiff{
			Name:         d.Name,
			Type:         d.Type,
			Model:        d.Model,
			AddedLines:   added,
			RemovedLines: removed,
			Highlights:   extractConfigHighlights(removed, added),
		})
	}

	report.AddedLinks, report.RemovedLinks = diffLinks(bLinks, aLinks)
	return report
}

func linkKey(l Link) string {
	a := l.From.Name + ":" + l.From.Port
	b := l.To.Name + ":" + l.To.Port
	if a > b {
		a, b = b, a
	}
	return a + "<->" + b + "|" + l.LinkType
}

func diffLinks(before, after []Link) (added, removed []Link) {
	bCounts := make(map[string]int, len(before))
	for _, l := range before {
		bCounts[linkKey(l)]++
	}
	aCounts := make(map[string]int, len(after))
	for _, l := range after {
		aCounts[linkKey(l)]++
	}

	seenAdd := make(map[string]int)
	for _, l := range after {
		k := linkKey(l)
		if seenAdd[k] < aCounts[k]-bCounts[k] {
			added = append(added, l)
			seenAdd[k]++
		}
	}
	seenRem := make(map[string]int)
	for _, l := range before {
		k := linkKey(l)
		if seenRem[k] < bCounts[k]-aCounts[k] {
			removed = append(removed, l)
			seenRem[k]++
		}
	}
	return added, removed
}

func diffLines(before, after []string) (removed, added []string) {
	n, m := len(before), len(after)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if before[i] == after[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	i, j := 0, 0
	for i < n && j < m {
		switch {
		case before[i] == after[j]:
			i++
			j++
		case dp[i+1][j] >= dp[i][j+1]:
			removed = append(removed, before[i])
			i++
		default:
			added = append(added, after[j])
			j++
		}
	}
	for ; i < n; i++ {
		removed = append(removed, before[i])
	}
	for ; j < m; j++ {
		added = append(added, after[j])
	}
	return removed, added
}

func extractConfigHighlights(removed, added []string) []string {
	tags := make(map[string]bool)
	scan := func(lines []string) {
		for _, raw := range lines {
			line := strings.ToLower(strings.TrimSpace(raw))
			switch {
			case strings.HasPrefix(line, "ip route ") || strings.HasPrefix(line, "router "):
				tags["routing"] = true
			case strings.HasPrefix(line, "ip address ") || strings.HasPrefix(line, "ip "):
				tags["IP addressing"] = true
			case strings.HasPrefix(line, "dhcp"):
				tags["DHCP"] = true
			case strings.HasPrefix(line, "dns"):
				tags["DNS"] = true
			case strings.HasPrefix(line, "service "):
				tags["services"] = true
			case strings.HasPrefix(line, "wireless "):
				tags["wireless"] = true
			case strings.HasPrefix(line, "module "):
				tags["hardware"] = true
			case strings.HasPrefix(line, "iot "):
				tags["iot"] = true
			case strings.HasPrefix(line, "interface "):
				tags["interfaces"] = true
			case strings.Contains(line, "vlan"):
				tags["VLANs"] = true
			case line == "shutdown" || line == "no shutdown":
				tags["interface state"] = true
			case strings.HasPrefix(line, "hostname "):
				tags["hostname"] = true
			}
		}
	}
	scan(removed)
	scan(added)

	out := make([]string, 0, len(tags))
	for k := range tags {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func deviceDiffLines(d Device) []string {
	var lines []string
	if len(d.RunningConfig) > 0 {
		lines = append(lines, d.RunningConfig...)
		lines = append(lines, moduleDiffLines(d.Modules)...)
		return lines
	}
	if d.HostConfig != nil {
		if d.HostConfig.Gateway != "" {
			lines = append(lines, "ip default-gateway "+d.HostConfig.Gateway)
		}
		if d.HostConfig.DNSServer != "" {
			lines = append(lines, "dns server "+d.HostConfig.DNSServer)
		}
		for i, p := range d.HostConfig.Ports {
			prefix := fmt.Sprintf("port[%d] ", i)
			if p.DHCPEnabled {
				lines = append(lines, prefix+"dhcp enabled")
			} else if p.IP != "" {
				lines = append(lines, fmt.Sprintf("%sip %s %s", prefix, p.IP, p.Subnet))
			}
			if p.Gateway != "" {
				lines = append(lines, prefix+"gateway "+p.Gateway)
			}
			if p.DNS != "" {
				lines = append(lines, prefix+"dns "+p.DNS)
			}
		}
	}
	if d.ServerServices != nil {
		s := d.ServerServices
		if s.HTTP.Enabled || s.HTTP.HTTPSEnabled {
			lines = append(lines, fmt.Sprintf("service http=%t https=%t", s.HTTP.Enabled, s.HTTP.HTTPSEnabled))
		}
		if s.DNS.Enabled || len(s.DNS.Records) > 0 {
			lines = append(lines, fmt.Sprintf("dns service=%t", s.DNS.Enabled))
			for _, r := range s.DNS.Records {
				lines = append(lines, fmt.Sprintf("dns record %s %s -> %s", r.Type, r.Name, r.IPAddress))
			}
		}
		for _, dp := range s.DHCP.Ports {
			if dp.Enabled || len(dp.Pools) > 0 {
				lines = append(lines, fmt.Sprintf("dhcp port %s enabled=%t", dp.PortName, dp.Enabled))
				for _, pool := range dp.Pools {
					lines = append(lines, fmt.Sprintf("dhcp pool %s %s/%s gw=%s dns=%s", pool.Name, pool.Network, pool.Mask, pool.DefaultRouter, pool.DNSServer))
				}
			}
		}
		if s.FTP.Enabled {
			lines = append(lines, fmt.Sprintf("service ftp=true accounts=%d", len(s.FTP.Accounts)))
		}
		if s.Email.SMTPEnabled || s.Email.POP3Enabled {
			lines = append(lines, fmt.Sprintf("service email domain=%s smtp=%t pop3=%t users=%d", s.Email.Domain, s.Email.SMTPEnabled, s.Email.POP3Enabled, len(s.Email.Users)))
		}
		if s.NTPEnabled {
			lines = append(lines, "service ntp=true")
		}
		if s.SyslogEnabled {
			lines = append(lines, "service syslog=true")
		}
		if s.ACSEnabled {
			lines = append(lines, "service acs=true")
		}
	}
	lines = append(lines, wirelessDiffLines(d.WirelessConfig)...)
	lines = append(lines, moduleDiffLines(d.Modules)...)
	lines = append(lines, iotDiffLines(d.IoTConfig)...)
	return lines
}
