package main

import (
	"math"
	"regexp"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	gossh "golang.org/x/crypto/ssh"
)

var sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")

func sized(w, h int) game {
	m, _ := newGame().Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m.(game)
}

func TestGameFrameSizeAndEdges(t *testing.T) {
	frame := sgr.ReplaceAllString(sized(80, 34).frame(), "")
	lines := strings.Split(frame, "\n")
	if len(lines) != 34 {
		t.Fatalf("got %d lines", len(lines))
	}
	for _, l := range lines[:33] {
		if len(l) != 80 {
			t.Fatalf("got %d columns: %q", len(l), l)
		}
	}
	if !strings.Contains(frame, "|") {
		t.Fatal("no wall edge in the start view")
	}
}

// Looking around from every open cell must not panic.
func TestGameRendersEverywhere(t *testing.T) {
	g := sized(160, 50)
	g.showMap = true
	for y, line := range maze {
		for x := range len(line) {
			if line[x] == '#' {
				continue
			}
			for a := range 8 {
				g.x, g.y, g.angle, g.tick = float64(x)+0.5, float64(y)+0.5, float64(a)*math.Pi/4, x+y+a
				g.frame()
			}
		}
	}
}

func TestGameWallsStopThePlayer(t *testing.T) {
	g := newGame()
	for i := range 2000 {
		g.angle += float64(i%7) * 0.3
		g = g.move(step)
		if cell(g.x, g.y) == '#' {
			t.Fatalf("inside a wall at %v,%v", g.x, g.y)
		}
	}
}

func TestGameMazeAndRays(t *testing.T) {
	seen := map[[2]int]bool{}
	var walk func(x, y int)
	walk = func(x, y int) {
		if maze[y][x] == '#' || seen[[2]int{x, y}] {
			return
		}
		seen[[2]int{x, y}] = true
		walk(x+1, y)
		walk(x-1, y)
		walk(x, y+1)
		walk(x, y-1)
	}
	walk(1, 1)
	for _, p := range append(gemSpots, point{14.5, 14.5}, newGame().ghost) {
		if !seen[[2]int{int(p.x), int(p.y)}] {
			t.Fatalf("cannot reach %v", p)
		}
	}
	if d := cast(1.5, 1.5, math.Pi).dist; math.Abs(d-0.5) > 1e-9 {
		t.Fatalf("distance to the west wall: %v", d)
	}
}

func TestGameRules(t *testing.T) {
	g := newGame()
	g.x, g.y = 14.5, 14.5
	if g.touch().won {
		t.Fatal("the exit opened without the gems")
	}
	g.gems = nil
	if !g.touch().won {
		t.Fatal("the exit did not open")
	}
	g = newGame()
	g.x, g.y = g.ghost.x, g.ghost.y
	if g = g.touch(); g.x != 1.5 || g.scare == 0 {
		t.Fatal("the ghost did not catch the player")
	}
	for i := range 5000 {
		g.tick = i
		g = g.moveGhost()
		if cell(g.ghost.x, g.ghost.y) == '#' {
			t.Fatalf("ghost inside a wall at %v", g.ghost)
		}
	}
}

func TestGameAnimationPausesAndResumes(t *testing.T) {
	var m tea.Model = sized(80, 34)
	var cmd tea.Cmd
	for range pauseAfter {
		m, cmd = m.Update(tickMsg{})
	}
	if cmd != nil || m.(game).ticking {
		t.Fatal("still animating without input")
	}
	m, cmd = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if cmd == nil {
		t.Fatal("a key did not restart the animation")
	}
	if _, cmd = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"}); cmd != nil {
		t.Fatal("a second animation loop started")
	}
}

func TestGameOverSSH(t *testing.T) {
	sess, err := dial(t, "player", nil).NewSession()
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.RequestPty("xterm-256color", 40, 100, gossh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	out := &syncBuf{}
	sess.Stdout = out
	in, _ := sess.StdinPipe()
	if err := sess.Start("game"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, out, "Find the gems")
	in.Write([]byte("q"))
	if err := sess.Wait(); err != nil {
		t.Fatal(err)
	}
}
