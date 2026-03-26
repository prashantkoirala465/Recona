package model

// Host represents a discovered network host.
type Host struct {
	IP        string
	Alive     bool
	OpenPorts []int
	Profile   DeviceProfile
}

// DeviceProfile holds inferred device information.
type DeviceProfile struct {
	DeviceType  string
	Description string
}

// ScanResult holds the complete scan output.
type ScanResult struct {
	Subnet string
	Hosts  []Host
}

// ScanConfig holds scan parameters.
type ScanConfig struct {
	Subnet            string
	Ports             []int
	DiscoveryTimeout  int // milliseconds
	PortScanTimeout   int // milliseconds
	DiscoveryWorkers  int
	PortScanWorkers   int
}

// DefaultPorts returns the predefined list of common ports to scan.
func DefaultPorts() []int {
	return []int{21, 22, 23, 25, 53, 80, 110, 139, 143, 443, 445, 3389}
}

// DiscoveryPorts returns ports used for initial host discovery.
func DiscoveryPorts() []int {
	return []int{22, 80, 443}
}

// DefaultConfig returns a ScanConfig with sensible defaults.
func DefaultConfig() ScanConfig {
	return ScanConfig{
		Ports:            DefaultPorts(),
		DiscoveryTimeout: 500,
		PortScanTimeout:  1000,
		DiscoveryWorkers: 100,
		PortScanWorkers:  50,
	}
}
