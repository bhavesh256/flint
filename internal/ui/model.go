/*
Model: A Go struct holding the complete state of your application
(cursor positions, loaded data, active tabs, error messages, window dimensions).
*/

package ui

import (
	"log"
	"os"
	"path/filepath"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)


type Item struct {
	title, desc string
}

func (i Item) Title() string       { return i.title }
func (i Item) Description() string { return i.desc }
func (i Item) FilterValue() string { return i.title }

type Model struct {
	newFileInput           textinput.Model
	createFileInputVisible bool
	currentFile            *os.File
	textarea               textarea.Model
	list                   list.Model
	showingList            bool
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
	ti.CharLimit = 156
	ti.SetWidth(20)
	ti.SetStyles(fileInputStyles())

	// initialize new text area
	ta := textarea.New()
	ta.Placeholder = "Once upon a time..."
	ta.ShowLineNumbers = false
	ta.SetStyles(textarea.DefaultStyles(true)) // default to dark styles.

	// list files
	notesList := ListFiles()
	finalList := list.New(notesList, customListDelegate(), 0, 0)
	finalList.SetShowTitle(false)
	finalList.SetShowHelp(false) // removes the duplicate grey help bar inside the box

	return Model{
		newFileInput:           ti,
		createFileInputVisible: false,
		textarea:               ta,
		list:                   finalList,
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

	vaultDir = filepath.Join(homeDir, ".flint")
}
