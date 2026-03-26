package network

import (
	"encoding/binary"
	"fmt"
	"net"
)

// DetectSubnet finds the first non-loopback IPv4 interface and returns its CIDR.
func DetectSubnet() (string, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("failed to list interfaces: %w", err)
	}

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip4 := ipNet.IP.To4()
			if ip4 == nil {
				continue
			}

			ones, _ := ipNet.Mask.Size()
			network := ip4.Mask(ipNet.Mask)
			return fmt.Sprintf("%s/%d", network.String(), ones), nil
		}
	}

	return "", fmt.Errorf("no suitable network interface found")
}

// GenerateIPs returns all usable host IPs in the given CIDR range.
// It excludes the network address and broadcast address.
func GenerateIPs(cidr string) ([]string, error) {
	_, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid CIDR %q: %w", cidr, err)
	}

	mask := binary.BigEndian.Uint32(ipNet.Mask)
	start := binary.BigEndian.Uint32(ipNet.IP.To4())
	broadcast := start | ^mask

	var ips []string
	for i := start + 1; i < broadcast; i++ {
		ipBytes := make(net.IP, 4)
		binary.BigEndian.PutUint32(ipBytes, i)
		ips = append(ips, ipBytes.String())
	}

	return ips, nil
}
