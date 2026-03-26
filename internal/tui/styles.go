package tui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	colorPrimary   = lipgloss.Color("#00D4AA")
	colorSecondary = lipgloss.Color("#7B61FF")
	colorAlive     = lipgloss.Color("#00FF88")
	colorDead      = lipgloss.Color("#FF4444")
	colorScanning  = lipgloss.Color("#FFAA00")
	colorSubtle    = lipgloss.Color("#666666")
	colorWhite     = lipgloss.Color("#FFFFFF")
	colorBg        = lipgloss.Color("#1A1A2E")
	colorPanelBg   = lipgloss.Color("#16213E")

	// Title bar
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(colorWhite).
			Background(colorPrimary).
			Padding(0, 2)

	// Status bar
	statusStyle = lipgloss.NewStyle().
			Foreground(colorScanning).
			Bold(true)

	// Host list
	hostItemStyle = lipgloss.NewStyle().
			PaddingLeft(2)

	hostSelectedStyle = lipgloss.NewStyle().
				PaddingLeft(1).
				Bold(true).
				Foreground(colorPrimary).
				Border(lipgloss.NormalBorder(), false, false, false, true).
				BorderForeground(colorPrimary)

	hostAliveStyle = lipgloss.NewStyle().
			Foreground(colorAlive)

	hostDeadStyle = lipgloss.NewStyle().
			Foreground(colorDead)

	// Detail panel
	detailHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(colorSecondary).
				MarginBottom(1)

	portOpenStyle = lipgloss.NewStyle().
			Foreground(colorAlive)

	profileStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)

	// Panels
	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorSubtle).
			Padding(1, 2)

	// Help bar
	helpStyle = lipgloss.NewStyle().
			Foreground(colorSubtle)

	// Banner
	bannerStyle = lipgloss.NewStyle().
			Foreground(colorPrimary).
			Bold(true)
)
