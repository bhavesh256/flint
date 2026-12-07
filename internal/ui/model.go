/*
Model: A Go struct holding the complete state of your application
(cursor positions, loaded data, active tabs, error messages, window dimensions).
*/

package ui

import (
	"fmt"
	"log"
	"os"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type Model struct {
	newFileInput           textinput.Model
	createFileInputVisible bool
	currentFile            *os.File
	textarea               textarea.Model
	width                  int
	height                 int
	quitting               bool
	err                    error
}

func InitialModel() Model {

	err := os.MkdirAll(vaultDir, 0750)
	if err != nil {
		log.Fatal(err)
	}

	// initialize new file input
	ti := textinput.New()
	ti.Placeholder = "Enter file name"
	ti.Focus()
	ti.CharLimit = 156
	ti.SetWidth(20)
	ti.SetStyles(fileInputStyles())

	// initialize new text area
	ta := textarea.New()
	ta.Placeholder = "Once upon a time..."
	ta.ShowLineNumbers = false
	ta.SetStyles(textarea.DefaultStyles(true)) // default to dark styles.
	ta.Focus()

	return Model{
		newFileInput:           ti,
		createFileInputVisible: false,
		textarea:               ta,
	}
}

func NewModel() Model {
	return InitialModel()
}

func (m Model) Init() tea.Cmd {
	return nil
}
func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatal("Error getting home directory", err)
	}

	vaultDir = fmt.Sprintf("%s/.flint", homeDir)
}
