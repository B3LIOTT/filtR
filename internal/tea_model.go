package internal

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type model struct {
	textInput textinput.Model
	encoder   Encoder
	encoded   string
	copied    bool
	width     int
	height    int
	// encoder menu state
	encoderName     string
	showEncoderMenu bool
	encoderIndex    int
}

// Creates the initial Tea model
// Default encoder is Base64
func InitialModel() model {
	ti := textinput.New()
	ti.Placeholder = "Enter your text here..."
	ti.Focus()
	ti.CharLimit = CharLimit
	ti.Width = TiWidth

	return model{
		textInput: ti,
		// default encoder
		encoder:         Base64Encoder(),
		encoderName:     "Base64",
		showEncoderMenu: false,
		encoderIndex:    0,
		encoded:         "",
		copied:          false,
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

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
				if m.textInput.Value() != "" {
					m.encoded = m.encoder.Encode(m.textInput.Value())
				}
				m.showEncoderMenu = false
				return m, nil
			}

			if m.encoded != "" {
				err := clipboard.WriteAll(m.encoded)
				if err == nil {
					m.copied = true
				}
			}
			m.textInput.SetValue("")
			m.encoded = ""
			return m, nil

		case KEY_Clear:
			// Clear input
			m.textInput.SetValue("")
			m.encoded = ""
			m.copied = false

		case KEY_ShowEncoderMenu:
			// toggle encoder menu
			m.showEncoderMenu = !m.showEncoderMenu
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

	// Update text input only when encoder menu is not open
	if !m.showEncoderMenu {
		m.textInput, cmd = m.textInput.Update(msg)
	}

	// Encode current input
	input := m.textInput.Value()
	if input != "" {
		m.encoded = m.encoder.Encode(input)
	} else {
		m.encoded = ""
	}

	return m, cmd
}

func (m model) View() string {
	var b strings.Builder

	// Title
	title := titleStyle.Render("filtR - Interactive payload encoder")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Current encoder info (use keybinding constant)
	current := labelStyle.Render("Encoder:") + " " + m.encoderName + "  " + helpStyle.Render(fmt.Sprintf("(press '%s' to change)", KEY_ShowEncoderMenu))
	b.WriteString(current)
	b.WriteString("\n\n")

	// Input section
	inputLabel := labelStyle.Render("Text:")
	b.WriteString(inputLabel)
	b.WriteString("\n")
	b.WriteString(m.textInput.View())
	b.WriteString("\n\n")

	// Encoded section
	encodedLabel := labelStyle.Render("Encoded:")
	b.WriteString(encodedLabel)
	b.WriteString("\n")

	if m.encoded != "" {
		// Wrap long encoded strings
		wrapped := WrapText(m.encoded, 65)
		encodedBox := encodedStyle.Render(wrapped)
		b.WriteString(encodedBox)
	} else {
		b.WriteString(helpStyle.Render("(empty)"))
	}

	b.WriteString("\n\n")

	// Success message
	if m.copied {
		b.WriteString(successStyle.Render("✓ Copied to clipboard!"))
		b.WriteString("\n\n")
	}

	// Help text (built from keybinding constants)
	helpStr := fmt.Sprintf(
		"Press %s to copy to clipboard. Press %s to clear input. Press %s or %s to exit.",
		KEY_Copy,
		KEY_Clear,
		KEY_ExitEncoderMenu,
		KEY_Exit,
	)
	b.WriteString(helpStyle.Render(helpStr))

	// If encoder menu open, render it below the help
	if m.showEncoderMenu {
		var menuBuilder strings.Builder
		for i, opt := range EncoderNames {
			if i == m.encoderIndex {
				menuBuilder.WriteString(menuSelectedStyle.Render(opt))
			} else {
				menuBuilder.WriteString(opt)
			}
			if i < len(EncoderNames)-1 {
				menuBuilder.WriteString("\n")
			}
		}
		b.WriteString("\n\n")
		b.WriteString(menuStyle.Render(menuBuilder.String()))
		b.WriteString("\n")
	}

	// Wrap in box
	content := boxStyle.Render(b.String())

	// Center the content
	return lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}
