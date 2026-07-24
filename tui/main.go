package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	// CLI flags
	serverURL := flag.String("server", "", "Deber API server URL (overrides config)")
	flag.Parse()

	// Load user config
	cfg := LoadConfig()

	// CLI flag overrides config
	if *serverURL != "" {
		cfg.ServerURL = *serverURL
	}

	// Create and run the TUI
	model := NewAppModel(cfg)
	program := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := program.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running Deber TUI: %v\n", err)
		os.Exit(1)
	}
}
