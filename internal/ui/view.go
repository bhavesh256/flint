/*
View: A pure function string that reads the Model and returns the exact
string representation to draw in the terminal.
*/

package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
)

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	welcome := titleStyle.Render("Welcome to Flint")
	help := helpStyle.Render("Ctrl+c: quit	Ctrl+n: new note")
	view := ""
	if m.createFileInputVisible {
		view = m.newFileInput.View()
	}

	if m.currentFile != nil {
		view = m.textarea.View()
	}

	return tea.NewView(
		fmt.Sprintf(
			"\n%s\n\n%s\n\n%s\n",
			welcome,
			view,
			help,
		),
	)
}
