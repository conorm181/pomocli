package main

import (
	"fmt"
	"os"
	"strconv"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	minutes := 25
	simple := false
	args := os.Args[1:]

	for len(args) > 0 {
		if args[0] == "-s" {
			simple = true
			args = args[1:]
			continue
		}
		n, err := strconv.Atoi(args[0])
		if err != nil || n <= 0 {
			fmt.Fprintf(os.Stderr, "Usage: pomocli [-s] [minutes]\n  -s       simple mode (no rockets)\n  minutes  positive integer (default: 25)\n")
			os.Exit(1)
		}
		minutes = n
		args = args[1:]
	}

	p := tea.NewProgram(newModel(minutes, simple, readAgenda()), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
