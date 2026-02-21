package main

import "time"

// Big block digits — 5 rows × 5 cols each.
var bigDigits = map[rune][]string{
	'0': {" ███ ", "█   █", "█   █", "█   █", " ███ "},
	'1': {"  █  ", " ██  ", "  █  ", "  █  ", "█████"},
	'2': {"████ ", "    █", " ███ ", "█    ", "█████"},
	'3': {"████ ", "    █", " ███ ", "    █", "████ "},
	'4': {"█   █", "█   █", "█████", "    █", "    █"},
	'5': {"█████", "█    ", "████ ", "    █", "████ "},
	'6': {" ████", "█    ", "████ ", "█   █", " ███ "},
	'7': {"█████", "    █", "   █ ", "  █  ", "  █  "},
	'8': {" ███ ", "█   █", " ███ ", "█   █", " ███ "},
	'9': {" ███ ", "█   █", " ████", "    █", " ███ "},
	':': {"     ", "  ●  ", "     ", "  ●  ", "     "},
}

type ship struct {
	x    int
	y    int
	kind int
}

var shipDesigns = []string{"░▒▓█▶", "~══▶", "·━━►", "*─▷"}
var shipColors = []string{"#cc6644", "#4488cc", "#ccaa44", "#55cc88"}

type phase int

const (
	workPhase phase = iota
	breakPhase
)

type tickMsg time.Time

type model struct {
	workDuration   time.Duration
	breakDuration  time.Duration
	deadline       time.Time
	pauseRemaining time.Duration
	phase          phase
	session        int
	paused         bool
	width          int
	height         int
	ships          []ship
	frame          int
	simple         bool
	agenda         []string
}

func newModel(minutes int, simple bool, agenda []string) model {
	work := time.Duration(minutes) * time.Minute
	brk := 5 * time.Minute
	if work >= 60*time.Minute {
		brk = 15 * time.Minute
	}
	return model{
		workDuration:   work,
		breakDuration:  brk,
		deadline:       time.Now().Add(work),
		pauseRemaining: work,
		phase:          workPhase,
		session:        1,
		width:          80,
		height:         24,
		simple:         simple,
		agenda:         agenda,
	}
}
