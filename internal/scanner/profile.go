package scanner

import "github.com/prashantkoirala/recona/internal/model"

// ProfileDevice infers device type from open ports.
func ProfileDevice(openPorts []int) model.DeviceProfile {
	if len(openPorts) == 0 {
		return model.DeviceProfile{DeviceType: "Unknown", Description: "No open ports detected"}
	}

	portSet := make(map[int]bool)
	for _, p := range openPorts {
		portSet[p] = true
	}

	hasSSH := portSet[22]
	hasTelnet := portSet[23]
	hasHTTP := portSet[80]
	hasHTTPS := portSet[443]
	hasSMB := portSet[445]
	hasRDP := portSet[3389]
	hasSMTP := portSet[25]
	hasPOP3 := portSet[110]
	hasIMAP := portSet[143]
	hasDNS := portSet[53]
	hasFTP := portSet[21]

	// Router/network device: SSH + Telnet + HTTP (management interface)
	if hasSSH && hasTelnet && hasHTTP {
		return model.DeviceProfile{
			DeviceType:  "Router/Network Device",
			Description: "SSH + Telnet + HTTP management interface",
		}
	}

	// Windows workstation: SMB + RDP
	if hasSMB && hasRDP {
		return model.DeviceProfile{
			DeviceType:  "Windows Workstation",
			Description: "SMB file sharing + Remote Desktop",
		}
	}

	// Mail server: SMTP + POP3/IMAP
	if hasSMTP && (hasPOP3 || hasIMAP) {
		return model.DeviceProfile{
			DeviceType:  "Mail Server",
			Description: "Mail services detected (SMTP + POP3/IMAP)",
		}
	}

	// Linux/Unix server: SSH + HTTP/HTTPS
	if hasSSH && (hasHTTP || hasHTTPS) {
		return model.DeviceProfile{
			DeviceType:  "Linux/Unix Server",
			Description: "SSH access with web services",
		}
	}

	// DNS server
	if hasDNS {
		return model.DeviceProfile{
			DeviceType:  "DNS Server",
			Description: "DNS service detected",
		}
	}

	// Web server: HTTP or HTTPS without SSH
	if hasHTTP || hasHTTPS {
		return model.DeviceProfile{
			DeviceType:  "Web Server",
			Description: "HTTP/HTTPS web services",
		}
	}

	// Windows file server: SMB only
	if hasSMB {
		return model.DeviceProfile{
			DeviceType:  "Windows File Server",
			Description: "SMB file sharing",
		}
	}

	// RDP only
	if hasRDP {
		return model.DeviceProfile{
			DeviceType:  "Windows (RDP)",
			Description: "Remote Desktop access",
		}
	}

	// SSH only
	if hasSSH {
		return model.DeviceProfile{
			DeviceType:  "Linux/Unix Host",
			Description: "SSH access",
		}
	}

	// FTP server
	if hasFTP {
		return model.DeviceProfile{
			DeviceType:  "FTP Server",
			Description: "FTP file transfer service",
		}
	}

	return model.DeviceProfile{
		DeviceType:  "Unknown",
		Description: "Could not determine device type",
	}
}

// ApplyProfiles sets the device profile for all hosts based on their open ports.
func ApplyProfiles(hosts []model.Host) []model.Host {
	for i := range hosts {
		hosts[i].Profile = ProfileDevice(hosts[i].OpenPorts)
	}
	return hosts
}
