package ui

import (
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const flintBanner = `
███████╗██╗     ██╗███╗   ██╗████████╗
██╔════╝██║     ██║████╗  ██║╚══██╔══╝
█████╗  ██║     ██║██╔██╗ ██║   ██║   
██╔══╝  ██║     ██║██║╚██╗██║   ██║   
██║     ███████╗██║██║ ╚████║   ██║   
╚═╝     ╚══════╝╚═╝╚═╝  ╚═══╝   ╚═╝`

func renderFooterKey(key, label string) string {
	return footerKeyStyle.Render(key) + footerDescStyle.Render(" "+label)
}

func renderMenuRow(key, label string) string {
	return lipgloss.JoinHorizontal(
		lipgloss.Center,
		menuKeyStyle.Render(key),
		menuLabelStyle.Render(label),
	)
}

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	contentWidth := max(44, m.width-8)

	// HOME SCREEN
	if !m.showingList && !m.createFileInputVisible && m.currentFile == nil {
		hero := logoStyle.Render(strings.TrimPrefix(flintBanner, "\n"))
		tagline := mutedStyle.Render("Strike a spark. Capture thoughts in plain Markdown.")

		actions := lipgloss.JoinVertical(
			lipgloss.Left,
			renderMenuRow("ctrl+n", "Create a new note"),
			"",
			renderMenuRow("ctrl+l", "Browse & search vault"),
			"",
			renderMenuRow("  q   ", "Quit Flint"),
		)

		homeCard := cardStyle.
			Width(min(62, contentWidth)).
			Render(actions)

		vaultInfo := mutedStyle.Render("Vault • " + vaultDir)

		var homeSections []string
		homeSections = append(homeSections, hero, tagline, "")
		if m.err != nil {
			homeSections = append(homeSections, errorStyle.Render("⚠ "+m.err.Error()))
		}
		homeSections = append(homeSections, homeCard, "", vaultInfo)

		return tea.NewView(appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, homeSections...)))
	}

	// INNER VIEWS (List, New Note, Editor)
	var mode string
	var shortcuts []string
	var body string

	switch {
	case m.showingList:
		mode = "VAULT"
		shortcuts = []string{
			renderFooterKey("enter", "open"),
			renderFooterKey("/", "filter"),
			renderFooterKey("del", "delete"),
			renderFooterKey("esc", "home"),
		}
		body = cardStyle.Width(contentWidth).Render(m.list.View())

	case m.createFileInputVisible:
		mode = "NEW NOTE"
		shortcuts = []string{
			renderFooterKey("enter", "create"),
			renderFooterKey("esc", "cancel"),
		}
		prompt := lipgloss.JoinVertical(
			lipgloss.Left,
			headingStyle.Render("Name your note"),
			mutedStyle.Render("Saved automatically as .md in your vault"),
			"",
			m.newFileInput.View(),
		)
		body = focusedCardStyle.Width(min(58, contentWidth)).Render(prompt)

	case m.currentFile != nil:
		mode = filepath.Base(m.currentFile.Name())
		shortcuts = []string{
			renderFooterKey("ctrl+s", "save & close"),
			renderFooterKey("esc", "discard"),
		}
		body = focusedCardStyle.Width(contentWidth).Render(m.textarea.View())
	}

	header := lipgloss.JoinHorizontal(
		lipgloss.Center,
		headerPillStyle.Render("✦ FLINT"),
		modeBadgeStyle.Render(mode),
		mutedStyle.Render("  ~/.flint"),
	)

	var sections []string
	sections = append(sections, header, "")
	if m.err != nil {
		sections = append(sections, errorStyle.Render("⚠ "+m.err.Error()))
	}
	sections = append(sections, body, "", strings.Join(shortcuts, footerDescStyle.Render("   •   ")))

	return tea.NewView(appStyle.Render(lipgloss.JoinVertical(lipgloss.Left, sections...)))
}
