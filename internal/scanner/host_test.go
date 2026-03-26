package scanner

import (
	"testing"
)

func TestProbeHost_Localhost(t *testing.T) {
	// localhost should be reachable on at least one common port in most environments
	alive := ProbeHost("127.0.0.1", []int{22, 80, 443}, 500)
	// We don't assert true/false since it depends on what's running locally
	// Just verify it doesn't panic and returns a bool
	_ = alive
}

func TestDiscoverHosts_EmptyList(t *testing.T) {
	hosts := DiscoverHosts([]string{}, []int{80}, 500, 10)
	if len(hosts) != 0 {
		t.Errorf("expected 0 hosts, got %d", len(hosts))
	}
}

func TestDiscoverHosts_Localhost(t *testing.T) {
	hosts := DiscoverHosts([]string{"127.0.0.1"}, []int{22, 80, 443}, 500, 10)
	if len(hosts) != 1 {
		t.Fatalf("expected 1 host result, got %d", len(hosts))
	}
	if hosts[0].IP != "127.0.0.1" {
		t.Errorf("expected IP 127.0.0.1, got %s", hosts[0].IP)
	}
	// Alive status depends on local services, just verify the struct is populated
}
