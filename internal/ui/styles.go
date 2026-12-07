package ui

import (
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	"charm.land/lipgloss/v2"
)

var (
	// Flint & Ember Palette
	sparkAmber  = lipgloss.Color("#F59E0B") // primary brand accent
	flameOrange = lipgloss.Color("#FB923C") // secondary warm highlight
	flintSlate  = lipgloss.Color("#18181B") // subtle elevated surface
	borderMuted = lipgloss.Color("#27272A") // resting border
	textPrimary = lipgloss.Color("#F4F4F5") // off-white body text
	textMuted   = lipgloss.Color("#71717A") // secondary metadata
	errorCoral  = lipgloss.Color("#F87171") // soft error state

	// Layout wrapper
	appStyle = lipgloss.NewStyle().Padding(1, 3)

	// Big ASCII hero banner on home screen
	logoStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(sparkAmber)

	// Compact top bar for inner views
	// Unified split-pill top bar: [ FLINT ][ VAULT ]
	headerPillStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#09090B")).
			Background(sparkAmber).
			Padding(0, 2)

	modeBadgeStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(textPrimary).
			Background(lipgloss.Color("#27272A")).
			Padding(0, 2)

	// Framed containers
	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderMuted).
			Padding(1, 2)

	focusedCardStyle = cardStyle.
				BorderForeground(sparkAmber)

	// Home action menu rows
	menuKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#09090B")).
			Background(flameOrange).
			Padding(0, 1)

	menuLabelStyle = lipgloss.NewStyle().
			Foreground(textPrimary).
			PaddingLeft(1)

	// Typography
	headingStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(textPrimary)

	mutedStyle = lipgloss.NewStyle().
			Foreground(textMuted)

	// Footer shortcuts
	footerKeyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(sparkAmber)

	footerDescStyle = lipgloss.NewStyle().
			Foreground(textMuted)

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(errorCoral).
			MarginBottom(1)

	docStyle = lipgloss.NewStyle().Margin(0, 1)
)

func fileInputStyles() textinput.Styles {
	s := textinput.DefaultStyles(true)
	s.Focused.Prompt = lipgloss.NewStyle().Foreground(sparkAmber).Bold(true)
	s.Focused.Text = lipgloss.NewStyle().Foreground(textPrimary)
	s.Cursor.Color = sparkAmber
	return s
}

func editorStyles() textarea.Styles {
	s := textarea.DefaultStyles(true)
	s.Focused.Base = lipgloss.NewStyle().Foreground(textPrimary)
	s.Focused.CursorLine = lipgloss.NewStyle().Background(flintSlate)
	s.Focused.Prompt = lipgloss.NewStyle().Foreground(sparkAmber)
	s.Cursor.Color = sparkAmber
	return s
}

func customListDelegate() list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		Foreground(sparkAmber).
		BorderLeftForeground(sparkAmber).
		Bold(true)
	d.Styles.SelectedDesc = d.Styles.SelectedDesc.
		Foreground(textMuted).
		BorderLeftForeground(sparkAmber)
	return d
}
