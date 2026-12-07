package ui

import tea "charm.land/bubbletea/v2"

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	return tea.NewView(titleStyle.Render("Flint"))
}