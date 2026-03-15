package styles

import "github.com/charmbracelet/lipgloss"

// Catppuccin Frappe palette
const (
	ColorBase    = "#303446"
	ColorText    = "#c6d0f5"
	ColorOverlay = "#737994"
	ColorSurface = "#51576d"
	ColorBlue    = "#8caaee"
	ColorGreen   = "#a6d189"
	ColorRed     = "#e78284"
	ColorCrust   = "#232634"
)

var (
	// Panel borders
	Border = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(ColorSurface))

	// Left panel (day list)
	LeftPanel = Border.
			Width(20).
			Padding(0, 1)

	// Right panel (entry preview)
	RightPanel = Border.
			Padding(0, 1)

	// List item — normal
	ListItem = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorText))

	// List item — selected
	ListItemSelected = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorBlue)).
				Bold(true)

	// List item — missing day marker
	MissingMark = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorRed))

	// List item — present day marker
	PresentMark = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorGreen))

	// Right panel header (date title)
	PanelHeader = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorText)).
			Bold(true).
			MarginBottom(1)

	// Entry content text
	EntryText = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorText))

	// Placeholder text when no entry exists
	Placeholder = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorOverlay)).
			Italic(true)

	// Status bar at the bottom
	StatusBar = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorOverlay)).
			MarginTop(1)
)
