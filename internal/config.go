package internal

import "github.com/charmbracelet/lipgloss"

const (
	CharLimit = 300 // Maximum number of characters allowed in the text input
	TiWidth   = 300 // Width of the text input box, in characters
	BoxWidth  = 70  // Window box width

	// Keybindings
	KEY_ShowEncoderMenu = "ctrl+e"
	KEY_Exit            = "ctrl+c"
	KEY_ExitEncoderMenu = "esc"
	KEY_Copy            = "enter"
	KEY_Clear           = "ctrl+u"
	KEY_ToggleDecode    = "ctrl+d"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FFD700")).
			Background(lipgloss.Color("#1a1a2e")).
			Padding(0, 1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#00D9FF")).
			Padding(1, 2).
			Width(BoxWidth)

	labelStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF88"))

	encodedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF88FF")).
			Background(lipgloss.Color("#1a1a1a")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#666666")).
			Italic(true)

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#00FF00"))

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FF4444"))

	menuStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder()).
			BorderForeground(lipgloss.Color("#00D9FF")).
			Padding(1, 2).
			Width(30)

	menuSelectedStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#000000")).
				Background(lipgloss.Color("#00D9FF"))
)
