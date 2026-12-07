package ui

import (
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			PaddingLeft(4).
			PaddingRight(4)

	helpStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#949292")).
			PaddingTop(2).
			PaddingLeft(2).
			PaddingRight(2)

	docStyle = lipgloss.NewStyle().Margin(1, 2)
)

func fileInputStyles() textinput.Styles {
	s := textinput.DefaultStyles(true)
	s.Cursor.Color = lipgloss.Color("#ffffff")
	return s
}
