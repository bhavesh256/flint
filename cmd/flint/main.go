package main

import (
	"fmt"
	"os"

	"github.com/bhavesh256/flint/internal/ui"

	tea "charm.land/bubbletea/v2"
)

func main() {
	p := tea.NewProgram(ui.NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running program: %v\n", err)
		os.Exit(1)
	}
}
