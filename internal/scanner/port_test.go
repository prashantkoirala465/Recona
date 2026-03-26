package scanner

import (
	"testing"

	"github.com/prashantkoirala/recona/internal/model"
)

func TestScanPort_Closed(t *testing.T) {
	// Port 1 is almost never open
	open := ScanPort("127.0.0.1", 1, 200)
	if open {
		t.Error("expected port 1 to be closed on localhost")
	}
}

func TestScanPorts_Localhost(t *testing.T) {
	openPorts := ScanPorts("127.0.0.1", []int{1, 2, 3}, 200, 5)
	// These ports should all be closed
	if len(openPorts) != 0 {
		t.Errorf("expected 0 open ports on 1,2,3; got %d", len(openPorts))
	}
}

func TestScanAliveHosts(t *testing.T) {
	input := []model.Host{
		{IP: "127.0.0.1", Alive: true},
		{IP: "192.0.2.1", Alive: false}, // TEST-NET, should not exist
	}

	results := ScanAliveHosts(input, []int{1, 2, 3}, 200, 5)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	// The non-alive host should not have been scanned
	for _, h := range results {
		if !h.Alive && len(h.OpenPorts) > 0 {
			t.Errorf("non-alive host %s should not have open ports", h.IP)
		}
	}
}
