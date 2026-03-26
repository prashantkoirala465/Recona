package scanner

import (
	"testing"

	"github.com/prashantkoirala/recona/internal/model"
)

func TestProfileDevice_LinuxServer(t *testing.T) {
	profile := ProfileDevice([]int{22, 80})
	if profile.DeviceType != "Linux/Unix Server" {
		t.Errorf("expected 'Linux/Unix Server', got %q", profile.DeviceType)
	}
}

func TestProfileDevice_WindowsWorkstation(t *testing.T) {
	profile := ProfileDevice([]int{445, 3389})
	if profile.DeviceType != "Windows Workstation" {
		t.Errorf("expected 'Windows Workstation', got %q", profile.DeviceType)
	}
}

func TestProfileDevice_WebServer(t *testing.T) {
	profile := ProfileDevice([]int{80, 443})
	if profile.DeviceType != "Web Server" {
		t.Errorf("expected 'Web Server', got %q", profile.DeviceType)
	}
}

func TestProfileDevice_NoPorts(t *testing.T) {
	profile := ProfileDevice([]int{})
	if profile.DeviceType != "Unknown" {
		t.Errorf("expected 'Unknown', got %q", profile.DeviceType)
	}
}

func TestProfileDevice_WindowsFileServer(t *testing.T) {
	profile := ProfileDevice([]int{445})
	if profile.DeviceType != "Windows File Server" {
		t.Errorf("expected 'Windows File Server', got %q", profile.DeviceType)
	}
}

func TestProfileDevice_Router(t *testing.T) {
	profile := ProfileDevice([]int{22, 23, 80})
	if profile.DeviceType != "Router/Network Device" {
		t.Errorf("expected 'Router/Network Device', got %q", profile.DeviceType)
	}
}

func TestProfileDevice_MailServer(t *testing.T) {
	profile := ProfileDevice([]int{25, 110, 143})
	if profile.DeviceType != "Mail Server" {
		t.Errorf("expected 'Mail Server', got %q", profile.DeviceType)
	}
}

func TestApplyProfiles(t *testing.T) {
	hosts := []model.Host{
		{IP: "10.0.0.1", Alive: true, OpenPorts: []int{22, 80}},
		{IP: "10.0.0.2", Alive: true, OpenPorts: []int{445, 3389}},
		{IP: "10.0.0.3", Alive: false, OpenPorts: nil},
	}
	result := ApplyProfiles(hosts)
	if result[0].Profile.DeviceType != "Linux/Unix Server" {
		t.Errorf("expected Linux/Unix Server, got %q", result[0].Profile.DeviceType)
	}
	if result[1].Profile.DeviceType != "Windows Workstation" {
		t.Errorf("expected Windows Workstation, got %q", result[1].Profile.DeviceType)
	}
	if result[2].Profile.DeviceType != "Unknown" {
		t.Errorf("expected Unknown for dead host, got %q", result[2].Profile.DeviceType)
	}
}
