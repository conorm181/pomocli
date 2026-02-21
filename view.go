package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func renderBigTime(timeStr, color string) string {
	rows := make([]string, 5)
	for _, ch := range timeStr {
		d, ok := bigDigits[ch]
		if !ok {
			continue
		}
		for i := range rows {
			rows[i] += d[i] + " "
		}
	}
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	parts := make([]string, len(rows))
	for i, row := range rows {
		parts[i] = style.Render(row)
	}
	return strings.Join(parts, "\n")
}

func renderBar(width int, pct float64, color string) string {
	if width < 1 {
		width = 1
	}
	filled := int(float64(width) * pct)
	if filled > width {
		filled = width
	}
	empty := width - filled
	bar := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(strings.Repeat("█", filled))
	bar += lipgloss.NewStyle().Foreground(lipgloss.Color("#3a3a3a")).Render(strings.Repeat("░", empty))
	return bar
}

func (m model) renderShipLine(startX, endX, y int) string {
	width := endX - startX
	if width <= 0 {
		return ""
	}

	chars := make([]rune, width)
	for i := range chars {
		chars[i] = ' '
	}
	kindAt := make([]int, width)
	for i := range kindAt {
		kindAt[i] = -1
	}

	for _, s := range m.ships {
		if s.y != y {
			continue
		}
		design := []rune(shipDesigns[s.kind])
		for i, ch := range design {
			screenX := s.x + i
			if screenX >= startX && screenX < endX {
				idx := screenX - startX
				chars[idx] = ch
				kindAt[idx] = s.kind
			}
		}
	}

	var sb strings.Builder
	i := 0
	for i < width {
		if kindAt[i] >= 0 {
			k := kindAt[i]
			j := i
			for j < width && kindAt[j] == k {
				j++
			}
			style := lipgloss.NewStyle().Foreground(lipgloss.Color(shipColors[k]))
			sb.WriteString(style.Render(string(chars[i:j])))
			i = j
		} else {
			j := i
			for j < width && kindAt[j] < 0 {
				j++
			}
			sb.WriteString(string(chars[i:j]))
			i = j
		}
	}

	return sb.String()
}

func (m model) View() string {
	remaining := time.Until(m.deadline)
	if m.paused {
		remaining = m.pauseRemaining
	}
	if remaining < 0 {
		remaining = 0
	}
	totalSecs := int(remaining.Seconds())
	mins := totalSecs / 60
	secs := totalSecs % 60
	timeStr := fmt.Sprintf("%02d:%02d", mins, secs)

	var phaseDuration time.Duration
	if m.phase == workPhase {
		phaseDuration = m.workDuration
	} else {
		phaseDuration = m.breakDuration
	}
	pctRemaining := remaining.Seconds() / phaseDuration.Seconds()
	pctElapsed := 1.0 - pctRemaining

	// Accent colour: green→yellow→red for work, steady blue for break.
	var accent string
	if m.phase == breakPhase {
		accent = "#4488cc"
	} else {
		switch {
		case pctRemaining > 0.5:
			accent = "#5AF78E"
		case pctRemaining > 0.25:
			accent = "#F3F99D"
		default:
			accent = "#FF5C57"
		}
	}

	barWidth := m.width - 12
	if barWidth > 50 {
		barWidth = 50
	}
	if barWidth < 10 {
		barWidth = 10
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#EE6FF8")).
		Render("P O M O D O R O")

	bigTime := renderBigTime(timeStr, accent)
	bar := renderBar(barWidth, pctElapsed, accent)

	sessionInfo := lipgloss.NewStyle().Foreground(lipgloss.Color("#888888")).Render(fmt.Sprintf("session %d", m.session))

	var status string
	switch {
	case m.paused:
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("#F3F99D")).Render("⏸  PAUSED")
	case m.phase == breakPhase:
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("#4488cc")).Render("☕  BREAK")
	default:
		status = lipgloss.NewStyle().Foreground(lipgloss.Color("#5AF78E")).Render("▶  FOCUS")
	}

	var hint string
	if m.phase == breakPhase && !m.paused {
		hint = "enter: skip break  •  space: pause  •  q: quit"
	} else {
		hint = "space: pause/resume  •  q: quit"
	}
	hintLine := lipgloss.NewStyle().Foreground(lipgloss.Color("#555555")).Render(hint)

	content := lipgloss.JoinVertical(lipgloss.Center,
		title,
		sessionInfo,
		"",
		bigTime,
		"",
		bar,
		"",
		status,
		hintLine,
	)

	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#5A56E0")).
		Padding(1, 3).
		Render(content)

	boxLines := strings.Split(box, "\n")
	boxWidth := lipgloss.Width(box)
	boxHeight := len(boxLines)

	// Optionally render agenda box below timer
	var agendaLines []string
	var agendaWidth, agendaHeight int
	if len(m.agenda) > 0 {
		agendaBox := renderAgendaBox(m.agenda, boxWidth)
		agendaLines = strings.Split(agendaBox, "\n")
		agendaWidth = lipgloss.Width(agendaBox)
		agendaHeight = len(agendaLines)
	}

	// Stack timer + agenda vertically, center the combined block
	totalH := boxHeight
	if agendaHeight > 0 {
		totalH += 1 + agendaHeight
	}
	boxY := (m.height - totalH) / 2
	if boxY < 0 {
		boxY = 0
	}
	agendaY := boxY + boxHeight + 1

	boxX := (m.width - boxWidth) / 2
	if boxX < 0 {
		boxX = 0
	}
	agendaX := (m.width - agendaWidth) / 2
	if agendaX < 0 {
		agendaX = 0
	}

	var screenLines []string
	for y := 0; y < m.height; y++ {
		switch {
		case y >= boxY && y < boxY+boxHeight:
			left := m.renderShipLine(0, boxX, y)
			mid := boxLines[y-boxY]
			right := m.renderShipLine(boxX+boxWidth, m.width, y)
			screenLines = append(screenLines, left+mid+right)
		case agendaHeight > 0 && y >= agendaY && y < agendaY+agendaHeight:
			left := m.renderShipLine(0, agendaX, y)
			mid := agendaLines[y-agendaY]
			right := m.renderShipLine(agendaX+agendaWidth, m.width, y)
			screenLines = append(screenLines, left+mid+right)
		default:
			screenLines = append(screenLines, m.renderShipLine(0, m.width, y))
		}
	}

	return strings.Join(screenLines, "\n")
}
