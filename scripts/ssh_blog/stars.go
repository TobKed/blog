// A star map of the blog in ASCII: ssh -t <host> stars
package main

import (
	"math"
	"time"

	tea "charm.land/bubbletea/v2"
)

const (
	homeArea = iota
	yearsArea
	essaysArea
	topicsArea
)

const (
	// Fast while the camera moves, slow when only the sky twinkles.
	starsFast  = 50 * time.Millisecond
	starsSlow  = 90 * time.Millisecond
	starsPause = 2 * time.Minute
	starsIntro = 33 * time.Millisecond

	startZoom, startPitch = 24.0, 0.42
	turnStep              = math.Pi / 16
)

// starTick carries its loop number, so a replaced loop dies out.
type starTick struct{ loop int }

// tap is a part of the screen that a click acts on.
type tap struct {
	kind, idx int
	x0, x1    int // columns, x1 is not included
	row, rows int // the row, and how many rows follow it
}

const (
	tapArea = iota
	tapYear
	tapPlanet
)

type starMap struct {
	sky    *galaxy
	reader model // shows what Enter opens

	width, height    int
	area, year, pick int

	yaw, lift    float64 // the camera follows the selection
	turn, tilt   float64 // added by the visitor
	zoom         float64
	warp         float64 // 0..1, planets fly out after a change of area
	dive         float64 // 0..1, the camera flies to the selection
	opening      bool
	inYear       bool    // in the years area: the posts of one year, not the years
	t            float64 // animation clock in seconds
	idle         time.Duration
	loop         int
	every        time.Duration // 0 when the animation is stopped
	drag, moved  bool
	dragX, dragY int
	intro        float64 // seconds left of the flight through the stars
	hits         *[]tap  // what a click does, drawn by the last frame
}

func newStarMap(sky *galaxy) starMap {
	return starMap{
		sky:    sky,
		reader: newModel(nil), // it only shows what the map opens
		year:   max(len(sky.years)-1, 0),
		zoom:   startZoom,
		warp:   0.15,
		every:  starsFast,
		intro:  introLen,
		hits:   new([]tap),
	}
}

func (s starMap) planets() []planet {
	switch {
	case s.area == homeArea:
		return s.sky.home
	case s.area == essaysArea:
		return s.sky.essays
	case s.area == topicsArea:
		return s.sky.topics
	case s.area == yearsArea && !s.inYear:
		return s.sky.yearPlanets
	case s.year < len(s.sky.byYear):
		return s.sky.byYear[s.year]
	}
	return nil
}

// position is the place of planet i of n in the world. Angle 0 is the front.
func (s starMap) position(i, n int) (x, y, z float64) {
	var a, r float64
	switch s.area {
	case homeArea:
		if i == 0 {
			return 0, 0, 0
		}
		a, r = float64(i-1)/float64(n-1)*2*math.Pi, 8
		if i%2 == 1 {
			r = 10.5
		}
		y = []float64{2.6, -2, 0.4}[i%3]
	case yearsArea:
		a, r = float64(i)/float64(n)*2*math.Pi, 11
	case topicsArea:
		a, r = float64(i)/float64(n)*2*math.Pi, 9
		y = []float64{1.2, -1, 0}[i%3]
	default:
		return helix(float64(i))
	}
	return math.Sin(a) * r, y, -math.Cos(a) * r
}

// helix is the spiral of essays.
func helix(i float64) (x, y, z float64) {
	return math.Sin(i*0.95) * 9, 6 - i*1.7, -math.Cos(i*0.95) * 9
}

// goal is where the camera wants to be for the selection.
func (s starMap) goal() (yaw, lift float64) {
	n := len(s.planets())
	if n == 0 || (s.area == homeArea && s.pick == 0) {
		return 0, 0
	}
	x, y, z := s.position(s.pick, n)
	if s.area == essaysArea {
		lift = y
	}
	return math.Atan2(x, -z), lift
}

// settle moves the camera the fraction f of the way, and reports if it still moves.
func (s *starMap) settle(f float64) bool {
	yaw, lift := s.goal()
	dyaw := math.Remainder(yaw-s.yaw, 2*math.Pi)
	var dive float64
	if s.opening {
		dive = 1
	}
	if math.Abs(dyaw) < 0.01 && math.Abs(lift-s.lift) < 0.05 && 1-s.warp < 0.01 && math.Abs(dive-s.dive) < 0.01 {
		s.yaw, s.lift, s.warp, s.dive = yaw, lift, 1, dive
		return false
	}
	s.yaw += dyaw * f
	s.lift += (lift - s.lift) * f
	s.warp += (1 - s.warp) * f * 0.8
	s.dive += (dive - s.dive) * f * 1.5
	return true
}

func starTickAfter(d time.Duration, loop int) tea.Cmd {
	return tea.Tick(d, func(time.Time) tea.Msg { return starTick{loop} })
}

// wake makes sure that the fast animation loop runs.
func (s *starMap) wake() tea.Cmd {
	s.idle = 0
	if s.every == starsFast {
		return nil
	}
	s.loop++
	s.every = starsFast
	return starTickAfter(s.every, s.loop)
}

func (s starMap) reading() bool { return s.reader.reading != nil || s.reader.sublist != nil }

func (s starMap) Init() tea.Cmd { return starTickAfter(starsIntro, s.loop) }

func (s starMap) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = min(msg.Width, 240), min(msg.Height, 70)
		r, cmd := s.reader.Update(msg)
		s.reader = r.(model)
		return s, cmd
	case starTick:
		return s.animate(msg)
	}
	if s.reading() {
		r, cmd := s.reader.Update(msg)
		s.reader = r.(model)
		if !s.reading() {
			return s, tea.Batch(cmd, s.wake())
		}
		return s, cmd
	}
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if s.intro > 0 && msg.String() != "ctrl+c" {
			s.intro = 0 // any key skips the flight
			return s, nil
		}
		return s.press(msg.String())
	case tea.MouseClickMsg:
		if s.intro > 0 {
			s.intro = 0
		} else if msg.Button == tea.MouseLeft {
			s.drag, s.moved, s.dragX, s.dragY = true, false, msg.X, msg.Y
		}
	case tea.MouseReleaseMsg:
		if s.drag && !s.moved {
			return s.click(msg.X, msg.Y)
		}
		s.drag = false
	case tea.MouseMotionMsg:
		if s.drag {
			s.moved = s.moved || msg.X != s.dragX || msg.Y != s.dragY
			// The sky follows the pointer.
			s.rotate(float64(s.dragX-msg.X)*0.04, float64(msg.Y-s.dragY)*0.08)
			s.dragX, s.dragY = msg.X, msg.Y
			return s, s.wake()
		}
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			s.zoomBy(-2)
		case tea.MouseWheelDown:
			s.zoomBy(2)
		}
		return s, s.wake()
	}
	return s, nil
}

func (s starMap) animate(msg starTick) (tea.Model, tea.Cmd) {
	if msg.loop != s.loop || s.reading() {
		return s, nil
	}
	if s.intro > 0 {
		s.intro -= starsIntro.Seconds()
		s.t += starsIntro.Seconds()
		return s, starTickAfter(starsIntro, s.loop)
	}
	s.t += s.every.Seconds()
	s.idle += s.every
	moving := s.settle(0.17)
	if s.opening && s.dive > 0.9 {
		return s.arrive()
	}
	switch {
	case s.idle >= starsPause:
		s.every = 0
		return s, nil
	case moving:
		s.every = starsFast
	default:
		s.every = starsSlow
	}
	return s, starTickAfter(s.every, s.loop)
}

// arrive opens the selection in the reader. The animation stops while reading.
func (s starMap) arrive() (tea.Model, tea.Cmd) {
	s.opening, s.dive, s.every, s.drag = false, 0, 0, false
	s.loop++
	if planets := s.planets(); s.pick < len(planets) {
		if gate := planets[s.pick].gate; gate > 0 {
			s.travel(gate-1, s.year)
			return s, s.wake()
		}
		if year := planets[s.pick].year; year > 0 {
			s.enterYear(year-1, 0)
			return s, s.wake()
		}
		if planets[s.pick].open != nil {
			s.reader = s.reader.open(*planets[s.pick].open)
			return s, nil
		}
	}
	return s, s.wake()
}

// click does what the clicked tab, year or planet says. A second click on the
// selected planet opens it.
func (s starMap) click(x, y int) (tea.Model, tea.Cmd) {
	s.drag = false
	for i := len(*s.hits) - 1; i >= 0; i-- {
		h := (*s.hits)[i]
		if x < h.x0 || x >= h.x1 || y != h.row && (y < h.row || y > h.row+h.rows) {
			continue
		}
		switch h.kind {
		case tapArea:
			s.travel(h.idx, s.year)
		case tapYear:
			s.enterYear(h.idx, 0)
		case tapPlanet:
			if h.idx == s.pick {
				s.opening = len(s.planets()) > 0
			} else {
				s.pick, s.turn, s.tilt = h.idx, 0, 0
			}
		}
		return s, s.wake()
	}
	return s, nil
}

func (s *starMap) rotate(turn, tilt float64) {
	s.turn += turn
	s.tilt = min(max(s.tilt+tilt, -startPitch-0.2), 1.1-startPitch)
}

func (s *starMap) zoomBy(d float64) { s.zoom = min(max(s.zoom+d, 18), 40) }

// travel changes the area or the year.
func (s *starMap) travel(area, year int) {
	s.area, s.year, s.pick, s.turn, s.tilt, s.warp, s.inYear = area, year, 0, 0, 0, 0.15, false
	if area == yearsArea {
		s.pick = min(year, max(len(s.sky.years)-1, 0)) // the ring of years starts at this year
	}
	_, s.lift = s.goal()
}

// enterYear flies to the posts of one year.
func (s *starMap) enterYear(year, pick int) {
	s.travel(yearsArea, year)
	s.inYear, s.pick = true, pick
}

func (s starMap) press(key string) (tea.Model, tea.Cmd) {
	if key == "ctrl+c" {
		return s, tea.Quit
	}
	if s.opening { // any key skips the flight
		return s.arrive()
	}
	n := len(s.planets())
	switch key {
	case "esc":
		switch {
		case s.area == yearsArea && s.inYear:
			s.travel(yearsArea, s.year) // back to the ring of years
		case s.area != homeArea:
			s.travel(homeArea, s.year)
		default:
			return s, tea.Quit
		}
	case "q":
		return s, tea.Quit
	case "1", "2", "3", "4":
		s.travel(int(key[0]-'1'), s.year)
	case "a", "left", "d", "right":
		back := key == "a" || key == "left"
		switch {
		case s.inYear && !back && s.pick == n-1 && s.year < len(s.sky.years)-1:
			s.enterYear(s.year+1, 0) // on to the next year
		case s.inYear && back && s.pick == 0 && s.year > 0:
			s.enterYear(s.year-1, 0)
			s.pick = max(len(s.planets())-1, 0)
		case n > 0:
			by := 1
			if back {
				by = n - 1
			}
			s.pick, s.turn, s.tilt = (s.pick+by)%n, 0, 0
		}
	case "w", "up", "s", "down":
		from := s.year
		if s.area == yearsArea && !s.inYear {
			from = s.pick // the selected year of the ring
		}
		year := from + 1
		if key == "s" || key == "down" {
			year = from - 1
		}
		switch {
		case s.area != yearsArea || !s.inYear:
			s.enterYear(from, 0)
		case year >= 0 && year < len(s.sky.years):
			s.enterYear(year, 0)
		}
	case "j":
		s.rotate(-turnStep, 0)
	case "l":
		s.rotate(turnStep, 0)
	case "i":
		s.rotate(0, 0.12)
	case "k":
		s.rotate(0, -0.12)
	case "+", "=":
		s.zoomBy(-2)
	case "-":
		s.zoomBy(2)
	case "0":
		s.turn, s.tilt, s.zoom = 0, 0, startZoom
	case "enter":
		s.opening = n > 0
	}
	return s, s.wake()
}

func (s starMap) View() tea.View {
	var v tea.View
	if s.reading() {
		v = s.reader.View()
	} else {
		v = tea.NewView(s.frame())
		v.AltScreen = true
		// Off in the reader, so that readers can select text there.
		v.MouseMode = tea.MouseModeCellMotion
	}
	return dark(v)
}
