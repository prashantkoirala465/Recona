package network

import (
	"net"
	"testing"
)

func TestParseCIDR(t *testing.T) {
	ips, err := GenerateIPs("192.168.1.0/30")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// /30 = 4 addresses, but we skip network and broadcast
	expected := []string{"192.168.1.1", "192.168.1.2"}
	if len(ips) != len(expected) {
		t.Fatalf("expected %d IPs, got %d", len(expected), len(ips))
	}
	for i, ip := range ips {
		if ip != expected[i] {
			t.Errorf("expected %s at index %d, got %s", expected[i], i, ip)
		}
	}
}

func TestParseCIDR24(t *testing.T) {
	ips, err := GenerateIPs("10.0.0.0/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// /24 = 256 addresses, skip network (10.0.0.0) and broadcast (10.0.0.255)
	if len(ips) != 254 {
		t.Fatalf("expected 254 IPs, got %d", len(ips))
	}
	if ips[0] != "10.0.0.1" {
		t.Errorf("expected first IP 10.0.0.1, got %s", ips[0])
	}
	if ips[253] != "10.0.0.254" {
		t.Errorf("expected last IP 10.0.0.254, got %s", ips[253])
	}
}

func TestInvalidCIDR(t *testing.T) {
	_, err := GenerateIPs("not-a-cidr")
	if err == nil {
		t.Fatal("expected error for invalid CIDR, got nil")
	}
}

func TestDetectSubnet(t *testing.T) {
	subnet, err := DetectSubnet()
	if err != nil {
		t.Skipf("skipping subnet detection test (no suitable interface): %v", err)
	}
	_, _, err = net.ParseCIDR(subnet)
	if err != nil {
		t.Fatalf("detected subnet %q is not valid CIDR: %v", subnet, err)
	}
}
