// A first-person maze in ASCII: ssh -t <host> game
package main

import (
	"math"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"
)

var maze = []string{
	"################",
	"#      #       #",
	"# #### # ##### #",
	"# #    #     # #",
	"# # ######## # #",
	"# #        # # #",
	"# ######## # # #",
	"#        # #   #",
	"######## # #####",
	"#      # #     #",
	"# #### # ##### #",
	"# #  #       # #",
	"# ## ####### # #",
	"#    #     # # #",
	"# ####  #  #  X#",
	"################",
}

const (
	step = 0.25
	turn = math.Pi / 24

	tickEvery = 60 * time.Millisecond
	// The animation stops without input, so the SSH idle timeout can fire.
	pauseAfter = int(90 * time.Second / tickEvery)
	ghostSpeed = 0.045
)

type point struct{ x, y float64 }

var gemSpots = []point{{3.5, 1.5}, {6.5, 3.5}, {3.5, 5.5}, {1.5, 9.5}, {13.5, 9.5}}

type tickMsg struct{}

func tick() tea.Cmd {
	return tea.Tick(tickEvery, func(time.Time) tea.Msg { return tickMsg{} })
}

type game struct {
	x, y, angle   float64
	width, height int
	gems          []point
	// The ghost walks from cell center to cell center.
	ghost, target, previous point
	tick, idle, steps       int
	scare                   int // ticks left to show that the ghost caught you
	ticking, showMap, won   bool
}

func newGame() game {
	ghost := point{9.5, 11.5}
	return game{
		x: 1.5, y: 1.5,
		gems:  slices.Clone(gemSpots),
		ghost: ghost, target: ghost, previous: ghost,
		ticking: true,
	}
}

func cell(x, y float64) byte { return maze[int(y)][int(x)] }

// move walks along the view direction and slides along walls.
func (g game) move(d float64) game {
	const margin = 0.2
	dx, dy := math.Cos(g.angle)*d, math.Sin(g.angle)*d
	if cell(g.x+dx+math.Copysign(margin, dx), g.y) != '#' {
		g.x += dx
	}
	if cell(g.x, g.y+dy+math.Copysign(margin, dy)) != '#' {
		g.y += dy
	}
	g.steps++
	return g.touch()
}

// touch applies what the player stands on or next to.
func (g game) touch() game {
	near := func(p point) bool { return math.Hypot(p.x-g.x, p.y-g.y) < 0.5 }
	g.gems = slices.DeleteFunc(slices.Clone(g.gems), near)
	g.won = g.won || (len(g.gems) == 0 && cell(g.x, g.y) == 'X')
	if !g.won && g.scare == 0 && near(g.ghost) {
		g.x, g.y, g.angle, g.scare = 1.5, 1.5, 0, 20
	}
	return g
}

func (g game) moveGhost() game {
	dx, dy := g.target.x-g.ghost.x, g.target.y-g.ghost.y
	if d := math.Hypot(dx, dy); d > ghostSpeed {
		g.ghost.x += dx / d * ghostSpeed
		g.ghost.y += dy / d * ghostSpeed
		return g
	}
	g.ghost = g.target
	var next []point
	for _, n := range []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		p := point{g.ghost.x + n.x, g.ghost.y + n.y}
		if cell(p.x, p.y) != '#' && p != g.previous {
			next = append(next, p)
		}
	}
	if len(next) == 0 {
		next = []point{g.previous}
	}
	g.previous, g.target = g.ghost, next[noise(g.tick, int(g.ghost.x*16+g.ghost.y))%len(next)]
	return g
}

func (g game) Init() tea.Cmd { return tick() }

func (g game) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		g.width, g.height = min(msg.Width, 240), min(msg.Height, 70)
	case tickMsg:
		g.tick++
		g.idle++
		g.scare = max(g.scare-1, 0)
		if !g.won {
			g = g.moveGhost().touch()
		}
		if g.idle >= pauseAfter {
			g.ticking = false
			return g, nil
		}
		return g, tick()
	case tea.KeyPressMsg:
		g.idle = 0
		switch key := msg.String(); {
		case key == "q" || key == "esc" || key == "ctrl+c":
			return g, tea.Quit
		case key == "r":
			n := newGame()
			n.width, n.height, n.showMap, n.ticking = g.width, g.height, g.showMap, g.ticking
			g = n
		case key == "m":
			g.showMap = !g.showMap
		case g.won:
		case key == "w" || key == "up":
			g = g.move(step)
		case key == "s" || key == "down":
			g = g.move(-step)
		case key == "a" || key == "left":
			g.angle -= turn
		case key == "d" || key == "right":
			g.angle += turn
		}
		if !g.ticking {
			g.ticking = true
			return g, tick()
		}
	}
	return g, nil
}

func (g game) View() tea.View {
	v := tea.NewView(g.frame())
	v.AltScreen = true
	return dark(v)
}
