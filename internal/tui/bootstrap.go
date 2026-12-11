package tui

import (
	"fmt"

	bubbletea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var titleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))

type bootstrapModel struct{}

// NewBootstrapModel returns the lightweight M1 Bootstrap screen. Conversation
// workflows are added in later, separately reviewed slices.
func NewBootstrapModel() bubbletea.Model {
	return bootstrapModel{}
}

func (bootstrapModel) Init() bubbletea.Cmd { return nil }

func (m bootstrapModel) Update(msg bubbletea.Msg) (bubbletea.Model, bubbletea.Cmd) {
	if _, ok := msg.(bubbletea.KeyPressMsg); ok {
		return m, bubbletea.Quit
	}
	return m, nil
}

func (bootstrapModel) View() bubbletea.View {
	content := fmt.Sprintf("%s\n\nM1 Bootstrap is ready. Conversation features will arrive in later M1 slices.\n\nPress any key to exit.", titleStyle.Render("Chat TUI"))
	view := bubbletea.NewView(content)
	view.AltScreen = true
	return view
}
