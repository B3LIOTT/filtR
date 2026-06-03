package internal

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	textarea textarea.Model
	viewport viewport.Model
	encoder  Encoder
	encoded  string
	copied   bool
	width    int
	height   int
	// encoder menu state
	encoderName     string
	showEncoderMenu bool
	encoderIndex    int
	// decode mode
	isDecodeMode bool
	decodeError  string
}

// Creates the initial Tea model
// Default encoder is Base64
func InitialModel() model {
	ta := textarea.New()
	ta.Placeholder = "Enter your text here..."
	ta.Focus()
	ta.CharLimit = CharLimit
	ta.SetWidth(40) // Start with a sensible width; will be updated by WindowSizeMsg
	ta.SetHeight(5) // Larger input area
	ta.ShowLineNumbers = false
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle() // Disable cursor line styling to keep it clean

	vp := viewport.New(0, 0)
	vp.Style = encodedStyle

	return model{
		textarea:        ta,
		viewport:        vp,
		// default encoder
		encoder:         Base64Encoder(),
		encoderName:     "Base64",
		showEncoderMenu: false,
		encoderIndex:    0,
		encoded:         "",
		copied:          false,
		isDecodeMode:    false,
		decodeError:     "",
	}
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Update textarea dimensions
		m.textarea.SetWidth(m.width - 10)

		// Update viewport dimensions
		vpWidth := m.width - 8
		if vpWidth < 10 {
			vpWidth = 10
		}
		m.viewport.Width = vpWidth

		vpHeight := m.height - 20 // Reserve more space for textarea and other UI elements
		if vpHeight < 5 {
			vpHeight = 5
		}
		m.viewport.Height = vpHeight

		// Update content with new width
		m.updateEncoded()

	case tea.KeyMsg:
		// Global keys
		switch msg.String() {
		case KEY_Exit:
			return m, tea.Quit

		case KEY_ExitEncoderMenu:
			// if the encoder menu is open, close it instead of quitting
			if m.showEncoderMenu {
				m.showEncoderMenu = false
				return m, nil
			}
			return m, tea.Quit

		case KEY_Copy:
			// if menu open, select encoder
			if m.showEncoderMenu {
				// apply selection
				m.encoder = Encoders[m.encoderIndex]
				m.encoderName = EncoderNames[m.encoderIndex]

				// recompute encoded
				m.updateEncoded()
				m.showEncoderMenu = false
				return m, nil
			}

			// In textarea, Enter normally adds a newline.
			// We can use Ctrl+Enter or a specific logic if we want to copy.
			// For now, let's keep Enter as "copy" unless the user is typing?
			// Bubbletea textarea handles Enter by default.
			// Let's change copy key to Ctrl+S or keep Enter if not focused?
			// Actually, let's keep KEY_Copy but be aware it might conflict.
			// If we want KEY_Copy (Enter) to copy, we might need to intercept it before textarea.

			if m.encoded != "" {
				err := clipboard.WriteAll(m.encoded)
				if err == nil {
					m.copied = true
				}
			}
			m.textarea.SetValue("")
			m.encoded = ""
			m.decodeError = ""
			m.viewport.SetContent("")
			return m, nil

		case KEY_Clear:
			// Clear input
			m.textarea.SetValue("")
			m.encoded = ""
			m.copied = false
			m.decodeError = ""
			m.viewport.SetContent("")

		case KEY_ShowEncoderMenu:
			// toggle encoder menu
			m.showEncoderMenu = !m.showEncoderMenu
			return m, nil

		case KEY_ToggleDecode:
			// toggle between encode and decode mode
			m.isDecodeMode = !m.isDecodeMode
			m.decodeError = ""
			// recompute with new mode
			m.updateEncoded()
			return m, nil
		}

		// If encoder menu is open, handle navigation keys
		if m.showEncoderMenu {
			switch msg.String() {
			case "up":
				if m.encoderIndex > 0 {
					m.encoderIndex--
				}
				return m, nil
			case "down":
				if m.encoderIndex < len(EncoderNames)-1 {
					m.encoderIndex++
				}
				return m, nil
			}
		}
	}

	// Update textarea only when encoder menu is not open
	if !m.showEncoderMenu {
		m.textarea, cmd = m.textarea.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Update viewport
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	// Encode or decode current input
	m.updateEncoded()

	return m, tea.Batch(cmds...)
}

func (m *model) updateEncoded() {
	input := m.textarea.Value()
	if input != "" {
		if m.isDecodeMode {
			decoded, err := m.encoder.Decode(input)
			if err != nil {
				m.decodeError = err.Error()
				m.encoded = ""
				m.viewport.SetContent(errorStyle.Render("Error: " + m.decodeError))
			} else {
				m.encoded = decoded
				m.decodeError = ""
				m.viewport.SetContent(WrapText(m.encoded, m.viewport.Width-2))
			}
		} else {
			m.encoded = m.encoder.Encode(input)
			m.decodeError = ""
			m.viewport.SetContent(WrapText(m.encoded, m.viewport.Width-2))
		}
	} else {
		m.encoded = ""
		m.decodeError = ""
		m.viewport.SetContent(helpStyle.Render("(empty)"))
	}
}

func (m model) View() string {
	// If the encoder menu is open, render it as a centered modal overlay
	if m.showEncoderMenu {
		var menuBuilder strings.Builder
		menuBuilder.WriteString(titleStyle.Render("Select Encoder") + "\n\n")
		for i, opt := range EncoderNames {
			if i == m.encoderIndex {
				menuBuilder.WriteString(menuSelectedStyle.Render(" > " + opt + " "))
			} else {
				menuBuilder.WriteString("   " + opt + " ")
			}
			if i < len(EncoderNames)-1 {
				menuBuilder.WriteString("\n")
			}
		}
		menuBuilder.WriteString("\n\n" + helpStyle.Render("Press Enter to select, Esc to cancel"))

		menuContent := boxStyle.Render(menuBuilder.String())

		return lipgloss.Place(
			m.width,
			m.height,
			lipgloss.Center,
			lipgloss.Center,
			menuContent,
		)
	}

	// Otherwise, render the main UI
	var b strings.Builder

	// Title
	title := titleStyle.Render("filtR - Interactive payload encoder")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Current encoder info
	modeStr := "Encode"
	if m.isDecodeMode {
		modeStr = "Decode"
	}
	current := labelStyle.Render("Encoder:") + " " + m.encoderName + " [" + modeStr + "]  " + helpStyle.Render(fmt.Sprintf("(press '%s' to change)", KEY_ShowEncoderMenu))
	b.WriteString(current)
	b.WriteString("\n\n")

	// Input section
	inputLabel := labelStyle.Render("Text:")
	b.WriteString(inputLabel)
	b.WriteString("\n")
	b.WriteString(m.textarea.View())
	b.WriteString("\n\n")

	// Encoded section
	if m.isDecodeMode {
		encodedLabel := labelStyle.Render("Decoded:")
		b.WriteString(encodedLabel)
	} else {
		encodedLabel := labelStyle.Render("Encoded:")
		b.WriteString(encodedLabel)
	}
	b.WriteString("\n")

	// Viewport for encoded content
	b.WriteString(m.viewport.View())

	b.WriteString("\n\n")

	// Success message
	if m.copied {
		b.WriteString(successStyle.Render("✓ Copied to clipboard!"))
		b.WriteString("\n\n")
	}

	// Help text
	helpStr := fmt.Sprintf(
		"Press %s to copy to clipboard. Press %s to clear. Press %s to toggle decode. Press %s or %s to exit.",
		KEY_Copy,
		KEY_Clear,
		KEY_ToggleDecode,
		KEY_ExitEncoderMenu,
		KEY_Exit,
	)
	b.WriteString(helpStyle.Render(helpStr))

	// Main UI content
	mainContent := boxStyle.Width(m.width - 4).Render(b.String())

	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		mainContent,
	)
}

