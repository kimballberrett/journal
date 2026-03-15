package main

import (
	"fmt"
	"github.com/kimballberrett/journal/internal"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	m := internal.NewModel()
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
