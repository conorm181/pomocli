package main

import (
	"math/rand"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func tickCmd() tea.Cmd {
	return tea.Tick(200*time.Millisecond, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tickCmd()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case " ", "p":
			m.paused = !m.paused
			if m.paused {
				m.pauseRemaining = time.Until(m.deadline)
			} else {
				m.deadline = time.Now().Add(m.pauseRemaining)
			}
		case "enter":
			if m.phase == breakPhase {
				m.phase = workPhase
				m.session++
				m.deadline = time.Now().Add(m.workDuration)
				m.pauseRemaining = m.workDuration
				m.paused = false
			}
		}

	case tickMsg:
		m.frame++

		// Advance ships
		alive := m.ships[:0]
		for i := range m.ships {
			m.ships[i].x += 2
			if m.ships[i].x < m.width+10 {
				alive = append(alive, m.ships[i])
			}
		}
		m.ships = alive

		// Spawn new ship occasionally
		if !m.simple && m.height > 0 && rand.Intn(15) == 0 {
			kind := rand.Intn(len(shipDesigns))
			y := rand.Intn(m.height)
			m.ships = append(m.ships, ship{
				x:    -len([]rune(shipDesigns[kind])),
				y:    y,
				kind: kind,
			})
		}

		// Timer logic — auto-transition between work and break
		if !m.paused && time.Now().After(m.deadline) {
			if m.phase == workPhase {
				playWorkDone()
				m.phase = breakPhase
				m.deadline = time.Now().Add(m.breakDuration)
				m.pauseRemaining = m.breakDuration
			} else {
				playBreakDone()
				m.phase = workPhase
				m.session++
				m.deadline = time.Now().Add(m.workDuration)
				m.pauseRemaining = m.workDuration
			}
		}

		return m, tickCmd()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	}
	return m, nil
}
