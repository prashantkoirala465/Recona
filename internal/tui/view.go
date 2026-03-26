package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const banner = `
 ____
|  _ \ ___  ___ ___  _ __   __ _
| |_) / _ \/ __/ _ \| '_ \ / _' |
|  _ <  __/ (_| (_) | | | | (_| |
|_| \_\___|\___\___/|_| |_|\__,_|
`

// View renders the entire TUI.
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	var b strings.Builder

	// Banner
	b.WriteString(bannerStyle.Render(banner))
	b.WriteString("\n")

	// Title bar
	subnet := m.config.Subnet
	if subnet == "" {
		subnet = "auto-detecting..."
	}
	title := titleStyle.Render(fmt.Sprintf(" RECONA  Subnet: %s ", subnet))
	b.WriteString(title)
	b.WriteString("\n\n")

	// Status
	b.WriteString(m.renderStatus())
	b.WriteString("\n\n")

	// Error state
	if m.err != nil {
		errStyle := lipgloss.NewStyle().Foreground(colorDead).Bold(true)
		b.WriteString(errStyle.Render(fmt.Sprintf("Error: %v", m.err)))
		b.WriteString("\n\n")
		b.WriteString(helpStyle.Render("Press 'r' to retry or 'q' to quit"))
		return b.String()
	}

	// Scanning state
	if m.scanning {
		b.WriteString(fmt.Sprintf("  %s %s\n", m.spinner.View(), m.phase))
		return b.String()
	}

	// Results
	if m.phase == "done" && len(m.hosts) > 0 {
		b.WriteString(m.renderPanels())
	} else if m.phase == "done" {
		b.WriteString(statusStyle.Render("  No alive hosts found on this subnet."))
		b.WriteString("\n")
	}

	// Help
	b.WriteString("\n")
	b.WriteString(helpStyle.Render("  ↑/↓ navigate  r rescan  q quit"))
	b.WriteString("\n")

	return b.String()
}

func (m Model) renderStatus() string {
	switch m.phase {
	case "discovering":
		return statusStyle.Render(fmt.Sprintf("  %s Discovering hosts...", m.spinner.View()))
	case "port-scanning":
		return statusStyle.Render(fmt.Sprintf("  %s Scanning ports on %d alive hosts...", m.spinner.View(), m.total))
	case "done":
		return statusStyle.Render(fmt.Sprintf("  Scan complete  %d hosts found", len(m.hosts)))
	case "error":
		return lipgloss.NewStyle().Foreground(colorDead).Render("  Scan failed")
	default:
		return statusStyle.Render("  Ready")
	}
}

func (m Model) renderPanels() string {
	leftWidth := 28
	rightWidth := m.width - leftWidth - 8
	if rightWidth < 30 {
		rightWidth = 30
	}

	// Left panel: host list
	var leftContent strings.Builder
	leftContent.WriteString(detailHeaderStyle.Render("HOSTS"))
	leftContent.WriteString("\n\n")

	for i, host := range m.hosts {
		indicator := "  "
		style := hostItemStyle

		if i == m.selected {
			indicator = "▸ "
			style = hostSelectedStyle
		}

		status := hostAliveStyle.Render("●")
		line := fmt.Sprintf("%s%s %s", indicator, status, host.IP)
		leftContent.WriteString(style.Render(line))
		leftContent.WriteString("\n")
	}

	left := panelStyle.
		Width(leftWidth).
		Render(leftContent.String())

	// Right panel: details of selected host
	var rightContent strings.Builder
	rightContent.WriteString(detailHeaderStyle.Render("DETAILS"))
	rightContent.WriteString("\n\n")

	if m.selected >= 0 && m.selected < len(m.hosts) {
		host := m.hosts[m.selected]

		rightContent.WriteString(fmt.Sprintf("  IP: %s\n\n", lipgloss.NewStyle().Bold(true).Render(host.IP)))

		// Device profile
		rightContent.WriteString(fmt.Sprintf("  Type: %s\n", profileStyle.Render(host.Profile.DeviceType)))
		rightContent.WriteString(fmt.Sprintf("  Info: %s\n\n",
			lipgloss.NewStyle().Foreground(colorSubtle).Render(host.Profile.Description)))

		// Open ports
		rightContent.WriteString("  Open Ports:\n")
		if len(host.OpenPorts) == 0 {
			rightContent.WriteString(fmt.Sprintf("    %s\n", lipgloss.NewStyle().Foreground(colorSubtle).Render("none")))
		} else {
			for _, port := range host.OpenPorts {
				svc := portServiceName(port)
				rightContent.WriteString(fmt.Sprintf("    %s  %s\n",
					portOpenStyle.Render(fmt.Sprintf("%-5d", port)),
					lipgloss.NewStyle().Foreground(colorSubtle).Render(svc),
				))
			}
		}
	}

	right := panelStyle.
		Width(rightWidth).
		Render(rightContent.String())

	return lipgloss.JoinHorizontal(lipgloss.Top, left, right)
}

func portServiceName(port int) string {
	services := map[int]string{
		21:   "FTP",
		22:   "SSH",
		23:   "Telnet",
		25:   "SMTP",
		53:   "DNS",
		80:   "HTTP",
		110:  "POP3",
		139:  "NetBIOS",
		143:  "IMAP",
		443:  "HTTPS",
		445:  "SMB",
		3389: "RDP",
	}
	if name, ok := services[port]; ok {
		return name
	}
	return "unknown"
}
