package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/saBIT-0/PortWarden/internal/scanner"
	"github.com/saBIT-0/PortWarden/internal/ui"
)

func main() {
	program := tea.NewProgram(ui.New(scanner.Scan, scanner.Terminate), tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "run failed: %v\n", err)
		os.Exit(1)
	}
}
