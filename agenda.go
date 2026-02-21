package main

import (
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func readAgenda() []string {
	data, err := os.ReadFile("agenda.txt")
	if err != nil {
		return nil
	}
	var items []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "- ") {
			items = append(items, strings.TrimPrefix(line, "- "))
		}
	}
	return items
}

func renderAgendaBox(items []string, outerWidth int) string {
	// border(1 each side) + padding(2 each side) = 6 overhead
	contentWidth := outerWidth - 6
	if contentWidth < 1 {
		contentWidth = 1
	}

	header := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#EE6FF8")).
		Width(contentWidth).
		Align(lipgloss.Center).
		Render("A G E N D A")

	bulletStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("#cccccc"))
	parts := make([]string, len(items)+2)
	parts[0] = header
	parts[1] = ""
	for i, item := range items {
		parts[i+2] = bulletStyle.Render("• " + item)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#5A56E0")).
		Padding(0, 2).
		Width(contentWidth).
		Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}
