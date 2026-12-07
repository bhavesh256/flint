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
	help := helpStyle.Render("Ctrl+n: new  •  Ctrl+l: list  •  Ctrl+s: save  •  Del: delete  •  Esc: back  •  Ctrl+c: quit")
	var view string
	if m.showingList {
		view = docStyle.Render(m.list.View())
	} else if m.createFileInputVisible {
		view = m.newFileInput.View()
	} else if m.currentFile != nil {
		view = m.textarea.View()
	}

	// show any file/save error instead of breaking the screen with fmt.Println
	if m.err != nil {
		view = fmt.Sprintf("Error: %v\n\n%s", m.err, view)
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
