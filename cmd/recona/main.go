package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/prashantkoirala/recona/internal/model"
	"github.com/prashantkoirala/recona/internal/tui"
)

func main() {
	subnet := flag.String("subnet", "", "Target subnet in CIDR notation (e.g., 192.168.1.0/24). Auto-detected if not specified.")
	portsFlag := flag.String("ports", "", "Comma-separated list of ports to scan (e.g., 22,80,443). Uses default list if not specified.")
	flag.Parse()

	config := model.DefaultConfig()

	if *subnet != "" {
		config.Subnet = *subnet
	}

	if *portsFlag != "" {
		ports, err := parsePorts(*portsFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		config.Ports = ports
	}

	p := tea.NewProgram(tui.New(config), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func parsePorts(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	ports := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		port, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid port %q: %w", p, err)
		}
		if port < 1 || port > 65535 {
			return nil, fmt.Errorf("port %d out of range (1-65535)", port)
		}
		ports = append(ports, port)
	}
	return ports, nil
}
