package main

import (
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestLeavesBeforeTheServerCuts(t *testing.T) {
	p := leaveInTime(newGame())
	quits := func(m tea.Model, after time.Duration) bool {
		_, cmd := m.Update(leaveCheck(time.Now().Add(after)))
		// The other command waits for the next check, so do not run it.
		done := make(chan tea.Msg, 1)
		go func() { done <- cmd() }()
		select {
		case msg := <-done:
			_, ok := msg.(tea.QuitMsg)
			return ok
		case <-time.After(100 * time.Millisecond):
			return false
		}
	}
	if quits(p, time.Minute) {
		t.Fatal("left too early")
	}
	if !quits(p, idleTimeout-leaveEarly+time.Second) {
		t.Fatal("did not leave an idle session")
	}
	p.input = time.Now().Add(maxTimeout)
	if !quits(p, maxTimeout-leaveEarly+time.Second) {
		t.Fatal("did not leave before the maximum session time")
	}
}
