package editor

import "github.com/MarkOne-dev/pkt-git/internal/xmledit"

// SetHostIP updates static IPv4 settings on a PC, Laptop, or Server host port
// and refreshes derived snapshot files.
func SetHostIP(xmlPath, deviceName, ip, subnet, gateway, dns string) error {
	return Apply(xmlPath, func(data []byte) ([]byte, error) {
		return xmledit.SetHostIP(data, deviceName, ip, subnet, gateway, dns)
	})
}

// SetHostDHCP enables DHCP on a PC, Laptop, or Server host port and refreshes
// derived snapshot files.
func SetHostDHCP(xmlPath, deviceName string) error {
	return Apply(xmlPath, func(data []byte) ([]byte, error) {
		return xmledit.SetHostDHCP(data, deviceName)
	})
}
