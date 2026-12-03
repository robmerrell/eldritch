package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/robmerrell/eldritch/internal/tui"
)

func main() {
	fileName := "./main.go"
	eldApp, err := tui.InitApp(&fileName)
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}

	defer eldApp.Close()

	p := tea.NewProgram(eldApp)

	// debug logging
	f, err := tea.LogToFile("/tmp/eld_debug.log", "debug")
	if err != nil {
		fmt.Println("fatal:", err)
		os.Exit(1)
	}
	defer f.Close()

	if _, err := p.Run(); err != nil {
		fmt.Printf("Error starting Eldritch: %v", err)
		os.Exit(1)
	}
}
