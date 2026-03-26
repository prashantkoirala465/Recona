package tui

import (
	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/prashantkoirala/recona/internal/model"
	"github.com/prashantkoirala/recona/internal/network"
	"github.com/prashantkoirala/recona/internal/scanner"
)

// Messages
type hostsDiscoveredMsg struct {
	hosts  []model.Host
	subnet string
}

type portsScanCompleteMsg struct {
	hosts []model.Host
}

type scanProgressMsg struct {
	current int
	total   int
	phase   string
}

type scanErrorMsg struct {
	err error
}

// Model is the Bubble Tea model for Recona.
type Model struct {
	config   model.ScanConfig
	hosts    []model.Host
	selected int
	scanning bool
	phase    string
	progress progress.Model
	spinner  spinner.Model
	current  int
	total    int
	width    int
	height   int
	err      error
}

// New creates a new TUI model with the given config.
func New(config model.ScanConfig) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(colorPrimary)

	p := progress.New(progress.WithDefaultGradient())

	return Model{
		config:   config,
		spinner:  s,
		progress: p,
		phase:    "idle",
	}
}

// Init starts the TUI and kicks off the initial scan.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.startScan(),
	)
}

func (m Model) startScan() tea.Cmd {
	return func() tea.Msg {
		subnet := m.config.Subnet
		if subnet == "" {
			var err error
			subnet, err = network.DetectSubnet()
			if err != nil {
				return scanErrorMsg{err: err}
			}
		}

		ips, err := network.GenerateIPs(subnet)
		if err != nil {
			return scanErrorMsg{err: err}
		}

		hosts := scanner.DiscoverHosts(
			ips,
			model.DiscoveryPorts(),
			m.config.DiscoveryTimeout,
			m.config.DiscoveryWorkers,
		)

		return hostsDiscoveredMsg{hosts: hosts, subnet: subnet}
	}
}

func (m Model) scanPorts(hosts []model.Host) tea.Cmd {
	return func() tea.Msg {
		scanned := scanner.ScanAliveHosts(
			hosts,
			m.config.Ports,
			m.config.PortScanTimeout,
			m.config.PortScanWorkers,
		)

		scanned = scanner.ApplyProfiles(scanned)

		return portsScanCompleteMsg{hosts: scanned}
	}
}
