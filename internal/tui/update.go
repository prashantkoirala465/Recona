package tui

import (
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/prashantkoirala/recona/internal/model"
)

// Update handles all messages and key events.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.progress.Width = msg.Width / 2
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case hostsDiscoveredMsg:
		m.hosts = msg.hosts
		m.config.Subnet = msg.subnet
		m.phase = "port-scanning"
		m.scanning = true
		aliveCount := 0
		for _, h := range m.hosts {
			if h.Alive {
				aliveCount++
			}
		}
		m.total = aliveCount
		return m, m.scanPorts(m.hosts)

	case portsScanCompleteMsg:
		m.hosts = msg.hosts
		m.scanning = false
		m.phase = "done"
		// Filter to only alive hosts for display
		var alive []model.Host
		for _, h := range m.hosts {
			if h.Alive {
				alive = append(alive, h)
			}
		}
		m.hosts = alive
		if len(m.hosts) > 0 {
			m.selected = 0
		}
		return m, nil

	case scanErrorMsg:
		m.err = msg.err
		m.scanning = false
		m.phase = "error"
		return m, nil
	}

	return m, nil
}

// View renders the TUI. Full implementation is in view.go (Task 12).
func (m Model) View() string {
	return ""
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.selected > 0 {
			m.selected--
		}

	case "down", "j":
		if m.selected < len(m.hosts)-1 {
			m.selected++
		}

	case "r":
		if !m.scanning {
			m.hosts = nil
			m.selected = 0
			m.scanning = true
			m.phase = "discovering"
			m.err = nil
			return m, tea.Batch(
				m.spinner.Tick,
				m.startScan(),
			)
		}
	}
	return m, nil
}
