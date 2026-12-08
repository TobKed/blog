package main

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

// When the server cuts a connection, the terminal keeps mouse reporting and the
// dark colors. So the 3D programs quit first, one minute before each timeout.
const (
	idleTimeout = 10 * time.Minute
	maxTimeout  = time.Hour
	leaveEarly  = time.Minute
)

type leaveCheck time.Time

func checkLater() tea.Cmd {
	return tea.Tick(15*time.Second, func(t time.Time) tea.Msg { return leaveCheck(t) })
}

type polite struct {
	tea.Model
	started, input time.Time
}

func leaveInTime(m tea.Model) polite {
	now := time.Now()
	return polite{Model: m, started: now, input: now}
}

func (p polite) Init() tea.Cmd { return tea.Batch(p.Model.Init(), checkLater()) }

func (p polite) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case leaveCheck:
		now := time.Time(msg)
		if now.Sub(p.input) >= idleTimeout-leaveEarly || now.Sub(p.started) >= maxTimeout-leaveEarly {
			return p, tea.Quit
		}
		return p, checkLater()
	case tea.KeyPressMsg, tea.MouseMsg:
		p.input = time.Now()
	}
	m, cmd := p.Model.Update(msg)
	p.Model = m
	return p, cmd
}
