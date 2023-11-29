package internal

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type PopupModel struct {
	Background tea.Model
	Message    string
}

func (p PopupModel) Init() tea.Cmd {
	return nil
}

func (p PopupModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc", "enter", "space":
			return p.Background, nil
		}
	default:
		_, cmd := p.Background.Update(msg)
		return p, cmd
	}


	return p, nil
}

func (p PopupModel) View() string {
	bg := p.Background.View()
	fg := lipgloss.NewStyle().
		BorderForeground(lipgloss.Color("240")).
		Border(lipgloss.DoubleBorder(), true).
		Padding(2, 4).
		SetString(p.Message + "\n\nPress enter to continue...").
		String()

	lines, widest := getLines(bg)
	return PlaceOverlay(widest/2, len(lines)/2, fg, bg, true)
}
