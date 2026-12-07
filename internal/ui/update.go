/*
Update: A function (tea.Model, tea.Cmd) that takes the current Model
and an incoming tea.Msg (an event), mutates the state, and optionally
returns a tea.Cmd (an asynchronous side effect).
*/

package ui

import (
	"fmt"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
)

var (
	vaultDir string
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		h, v := docStyle.GetFrameSize()
		m.list.SetSize(msg.Width-h-8, max(5, msg.Height-v-11))
		m.textarea.SetWidth(max(36, msg.Width-14))
		m.textarea.SetHeight(max(6, msg.Height-11))
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			if m.currentFile != nil {
				_ = m.currentFile.Close()
			}
			m.quitting = true
			return m, tea.Quit

		case "q":
			// only quit if the user isn't typing in an input, editor, or list filter
			if m.currentFile != nil || m.createFileInputVisible || (m.showingList && m.list.FilterState() == list.Filtering) {
				break
			}
			m.quitting = true
			return m, tea.Quit

		case "ctrl+n":
			if m.currentFile != nil {
				_ = m.currentFile.Close()
				m.currentFile = nil
				m.textarea.SetValue("")
			}
			m.textarea.Blur()
			m.showingList = false
			m.err = nil

			m.createFileInputVisible = true
			m.newFileInput.Focus()
			return m, nil

		case "ctrl+s":
			// write and close
			if m.currentFile == nil {
				break
			}
			if err := m.currentFile.Truncate(0); err != nil {
				m.err = fmt.Errorf("can not save the file: %w", err)
				return m, nil
			}

			if _, err := m.currentFile.Seek(0, 0); err != nil {
				m.err = fmt.Errorf("can not save the file: %w", err)
				return m, nil
			}

			if _, err := m.currentFile.WriteString(m.textarea.Value()); err != nil {
				m.err = fmt.Errorf("can not save the file: %w", err)
				return m, nil
			}

			if err := m.currentFile.Close(); err != nil {
				m.err = fmt.Errorf("can not save the file: %w", err)
			}

			m.currentFile = nil
			m.textarea.SetValue("")
			m.textarea.Blur()
			m.list.SetItems(ListFiles())

			return m, nil

		case "ctrl+d", "delete":
			// only delete when viewing the list (and not actively typing a filter)
			if !m.showingList || m.list.FilterState() == list.Filtering {
				break
			}

			if selected, ok := m.list.SelectedItem().(Item); ok {
				filePath := filepath.Join(vaultDir, selected.title)
				if err := os.Remove(filePath); err != nil {
					m.err = err
					return m, nil
				}

				m.err = nil
				m.list.SetItems(ListFiles())
			}
			return m, nil

		case "ctrl+l":
			// clean up other active states so views don't overlap
			if m.currentFile != nil {
				_ = m.currentFile.Close()
				m.currentFile = nil
				m.textarea.SetValue("")
			}
			m.textarea.Blur()
			m.createFileInputVisible = false
			m.newFileInput.Blur()
			m.newFileInput.SetValue("")
			m.err = nil

			// refresh the file list and show it
			m.list.SetItems(ListFiles())
			m.showingList = true
			return m, nil

		case "esc":
			if m.currentFile != nil {
				_ = m.currentFile.Close()
				m.currentFile = nil
				m.textarea.SetValue("")
				m.textarea.Blur()
			}
			m.createFileInputVisible = false
			m.newFileInput.SetValue("")
			m.newFileInput.Blur()
			m.showingList = false
			m.err = nil
			return m, nil

		case "enter":
			if m.currentFile != nil {
				break
			}

			if m.showingList {
				// don't intercept enter while typing a filter query
				if m.list.FilterState() == list.Filtering {
					break
				}

				if selected, ok := m.list.SelectedItem().(Item); ok {
					filePath := filepath.Join(vaultDir, selected.title)
					content, err := os.ReadFile(filePath)
					if err != nil {
						m.err = err
						return m, nil
					}

					f, err := os.OpenFile(filePath, os.O_RDWR, 0644)
					if err != nil {
						m.err = err
						return m, nil
					}

					m.currentFile = f
					m.textarea.SetValue(string(content))
					m.textarea.Focus()
					m.showingList = false
					m.err = nil
				}
				return m, nil
			}

			// create
			if m.createFileInputVisible {
				fileName := m.newFileInput.Value()
				if fileName != "" {
					filePath := filepath.Join(vaultDir, fileName+".md")

					if _, err := os.Stat(filePath); err == nil {
						m.err = fmt.Errorf("file %s.md already exists", fileName)
						return m, nil
					}

					f, err := os.Create(filePath)
					if err != nil {
						m.err = err
						return m, nil
					}

					m.currentFile = f
					m.createFileInputVisible = false
					m.newFileInput.Blur()
					m.newFileInput.SetValue("")
					m.textarea.SetValue("")
					m.textarea.Focus()
					m.err = nil
				}
				return m, nil
			}
		}

	case errMsg:
		m.err = msg.err
		return m, nil
	}

	if m.createFileInputVisible {
		m.newFileInput, cmd = m.newFileInput.Update(msg)
	}

	if m.currentFile != nil {
		m.textarea, cmd = m.textarea.Update(msg)
	}

	if m.showingList {
		m.list, cmd = m.list.Update(msg)
	}

	return m, cmd
}

func ListFiles() []list.Item {
	Items := make([]list.Item, 0)

	entries, err := os.ReadDir(vaultDir)
	if err != nil {
		return Items
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			info, err := entry.Info()
			if err != nil {
				continue
			}

			lastModified := info.ModTime().Format("2006-01-02 15:04")

			Items = append(Items, Item{
				title: entry.Name(),
				desc:  fmt.Sprintf("Last Modified: %s", lastModified),
			})
		}
	}
	return Items
}
