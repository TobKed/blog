package main

import (
	"math"
	"slices"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	night = lipgloss.Color("#1e1e2e")
	ink   = lipgloss.Color("#cdd6f4")
)

// dark gives a view the colors that the 3D scenes are drawn for, also on a
// light terminal.
func dark(v tea.View) tea.View {
	v.BackgroundColor, v.ForegroundColor = night, ink
	return v
}

// unitCircle holds the points of an orbit line.
var unitCircle = func() (points [220][2]float64) {
	for i := range points {
		a := float64(i) / float64(len(points)) * 2 * math.Pi
		points[i] = [2]float64{math.Sin(a), -math.Cos(a)}
	}
	return
}()

// camera holds what stays the same during one frame.
type camera struct {
	canvas
	rows           int // the scene is above the text card
	cos, sin       float64
	cosUp, sinUp   float64
	lift, zoom     float64
	focal, centerY float64
	wide           float64 // stretches orbits sideways in short windows
	// The flight to the selected planet magnifies around it.
	grow, shiftX, shiftY float64
}

// spot is a point on the screen. z is the depth behind the sun.
type spot struct{ x, y, s, z float64 }

// view turns and tilts a world point, and gives it relative to the camera.
func (c *camera) view(x, y, z float64) (vx, vy, vz float64) {
	vx, flat, up := x*c.cos+z*c.sin, -x*c.sin+z*c.cos, y-c.lift
	return vx, up*c.cosUp + flat*c.sinUp, -up*c.sinUp + flat*c.cosUp
}

func (c *camera) project(vx, vy, vz float64) (spot, bool) {
	depth := c.zoom + vz
	if depth < 2 {
		return spot{}, false
	}
	s := c.focal / depth
	x, y := float64(c.w)/2+vx*s*c.wide, c.centerY-vy*s/2
	return spot{x*c.grow + c.shiftX, y*c.grow + c.shiftY, s * c.grow, vz}, true
}

// plot draws into the scene only.
func (c *camera) plot(x, y float64, ch rune, color uint8) {
	if row := int(math.Floor(y + 0.5)); row >= 0 && row < c.rows {
		c.set(int(math.Floor(x+0.5)), row, ch, color)
	}
}

func (c *canvas) text(col, row int, s string, color uint8) {
	for _, r := range s {
		c.set(col, row, r, color)
		col++
	}
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:max(n-3, 0)]) + "..."
	}
	return s
}

func (c *camera) orbit(x, y, z float64, color rgb) {
	if p, ok := c.project(c.view(x, y, z)); ok {
		c.plot(p.x, p.y, '·', color.at(min(max(30/(c.zoom+p.z), 0.5), 1.5)))
	}
}

func (s starMap) camera(w, h int) camera {
	rows := h - 6
	c := camera{
		canvas:  newCanvas(w, h),
		rows:    rows,
		lift:    s.lift,
		zoom:    s.zoom,
		focal:   min(float64(w)*0.8, float64(rows)*2.85),
		centerY: float64(rows) * 0.41,
		grow:    1,
	}
	c.wide = min(max(float64(w)*0.8/c.focal, 1), 1.9)
	c.sin, c.cos = math.Sincos(s.yaw + s.turn)
	c.sinUp, c.cosUp = math.Sincos(startPitch + s.tilt)
	return c
}

// keepInView moves the scene up when the selected planet comes so near that
// the text card would cover it.
func (s starMap) keepInView(c *camera, planets []planet) float64 {
	if s.pick >= len(planets) {
		return 0
	}
	x, y, z := s.position(s.pick, len(planets))
	p, ok := c.project(c.view(x*s.warp, y*s.warp, z*s.warp))
	if !ok {
		return 0
	}
	half := math.Max(planets[s.pick].radius, 1) * 1.45 * p.s / 2
	over := max(p.y+half+3-float64(c.rows-1), 0)
	return -min(over, max(p.y-half-1, 0)) // the top of the planet stays in view
}

func (s starMap) frame() string {
	w, h := s.width, s.height
	if w < 60 || h < 20 {
		return "Make the terminal larger (60x20). q quits."
	}
	if s.intro > 0 {
		return strings.TrimSuffix(s.flight(), "\n")
	}
	*s.hits = (*s.hits)[:0]
	c := s.camera(w, h)
	s.nebula(&c)
	s.stars(&c)
	s.meteor(&c)
	planets := s.planets()
	n := len(planets)
	c.shiftY = s.keepInView(&c, planets)
	s.orbits(&c, n)
	if s.area == yearsArea && s.inYear && n > 0 {
		s.belt(&c)
	}

	type body struct {
		planet
		i          int
		vx, vy, vz float64
		spot       spot
		ok         bool
	}
	bodies := make([]body, 0, n+1)
	for i, p := range planets {
		x, y, z := s.position(i, n)
		b := body{planet: p, i: i}
		b.vx, b.vy, b.vz = c.view(x*s.warp, y*s.warp, z*s.warp)
		bodies = append(bodies, b)
	}
	if s.area == yearsArea && n > 0 {
		label := "YEARS"
		if s.inYear {
			label = s.sky.years[s.year]
		}
		b := body{planet: planet{label: label, color: rgb{5, 3, 0}, radius: 2.3}, i: -1}
		b.vx, b.vy, b.vz = c.view(0, 0, 0)
		bodies = append(bodies, b)
	}
	if s.dive > 0 && s.pick < n {
		base := c.shiftY
		c.shiftY = 0
		if f, ok := c.project(bodies[s.pick].vx, bodies[s.pick].vy, bodies[s.pick].vz); ok {
			c.grow = 1 + s.dive*3
			mx, my := float64(w)/2, float64(c.rows)/2
			c.shiftX = mx - (mx+(f.x-mx)*s.dive)*c.grow
			c.shiftY = my - (c.centerY+(f.y-c.centerY)*s.dive)*c.grow + base*(1-s.dive)
		} else {
			c.shiftY = base
		}
	}
	for i := range bodies {
		b := &bodies[i]
		b.spot, b.ok = c.project(b.vx, b.vy, b.vz)
	}
	// Far to near.
	slices.SortStableFunc(bodies, func(a, b body) int {
		switch {
		case a.vz > b.vz:
			return -1
		case a.vz < b.vz:
			return 1
		}
		return 0
	})

	var labels []body
	for _, b := range bodies {
		if !b.ok {
			continue
		}
		sun := b.i == -1 || (s.area == homeArea && b.i == 0)
		on := b.i == s.pick
		r := b.radius
		if on && !sun {
			r *= 1.45
		}
		if sun {
			r += math.Sin(s.t*2) * 0.08
		}
		rx := r * b.spot.s
		if b.i >= 0 {
			half, tall := max(int(rx)+1, 2), max(int(rx/2), 1)
			*s.hits = append(*s.hits, tap{kind: tapPlanet, idx: b.i, x0: int(b.spot.x) - half, x1: int(b.spot.x) + half + 1, row: int(b.spot.y+0.5) - tall, rows: 2 * tall})
		}
		// The selection has two moons, essays and year summaries have one.
		moons := 0
		switch {
		case sun:
			s.corona(&c, b.spot, rx)
		case on:
			moons = 2
			s.halo(&c, b.spot, rx, b.color)
		case b.radius >= 1:
			moons = 1
		}
		s.moons(&c, b.spot, rx, moons, b.i, true)
		s.sphere(&c, b.spot, r, b.color, b.vx, b.vy, b.vz, on, sun)
		if b.saturn {
			for k := 0; k < len(unitCircle); k += 3 {
				dx, dy := unitCircle[k][0], -unitCircle[k][1]
				if dy < 0 && math.Abs(dx)*1.9 < 1 {
					continue // behind the planet
				}
				c.plot(b.spot.x+dx*rx*1.9, b.spot.y+dy*rx*0.4, '=', rgb{5, 4, 2}.at(1))
			}
		}
		s.moons(&c, b.spot, rx, moons, b.i, false)
		if on && b.spot.y < float64(c.rows) {
			c.plot(b.spot.x-rx-3, b.spot.y, '>', yellow.at(1))
			c.plot(b.spot.x-rx-2, b.spot.y, '>', yellow.at(1))
			c.plot(b.spot.x+rx+2, b.spot.y, '<', yellow.at(1))
			c.plot(b.spot.x+rx+3, b.spot.y, '<', yellow.at(1))
		}
		if sun {
			b.label = " " + b.label + " "
		} else {
			b.spot.y = min(b.spot.y+rx/2+1, float64(c.rows-1))
			// Only the neighbours of a selected essay show their titles.
			if s.area == essaysArea && (b.i < s.pick-2 || b.i > s.pick+2) {
				continue
			}
		}
		labels = append(labels, b)
	}
	// The selection and the sun come first, then the nearest. A label that
	// would cover another one is left out.
	slices.Reverse(labels)
	rank := func(b body) int {
		switch {
		case b.i == s.pick:
			return 0
		case b.i == -1 || (s.area == homeArea && b.i == 0):
			return 1
		}
		return 2
	}
	slices.SortStableFunc(labels, func(a, b body) int { return rank(a) - rank(b) })
	type span struct{ row, from, to int }
	taken := make([]span, 0, len(labels))
	for _, b := range labels {
		color := white.at(0.6)
		if b.i == s.pick {
			color = white.at(1)
		}
		length := len([]rune(b.label))
		at := span{row: int(b.spot.y + 0.5), from: int(b.spot.x+0.5) - length/2}
		at.to = at.from + length
		covers := slices.ContainsFunc(taken, func(o span) bool { return o.row == at.row && at.from <= o.to && o.from <= at.to })
		if !covers && at.row >= 0 && at.row < c.rows {
			taken = append(taken, at)
			c.text(at.from, at.row, b.label, color)
			if b.i >= 0 {
				*s.hits = append(*s.hits, tap{kind: tapPlanet, idx: b.i, x0: at.from, x1: at.to, row: at.row})
			}
		}
	}
	s.card(&c, planets)
	return strings.TrimSuffix(c.String(), "\n")
}

// stars turn with the camera. Far stars move less than near ones.
func (s starMap) stars(c *camera) {
	turn := s.yaw + s.turn
	mx, my := float64(c.w)/2, float64(c.rows)/2
	for i := range c.w * 8 / 5 {
		near := i%3 != 0
		a, drop := float64(i)*2.399+turn*0.55, 5.0
		if near {
			a, drop = float64(i)*2.399+turn, 9
		}
		sin, cos := math.Sincos(a)
		if cos < 0 {
			continue
		}
		x := mx + sin*float64(c.w)*0.7
		y := my + (float64(i*37%101)/101-0.5)*float64(c.rows)*1.2 - (startPitch+s.tilt)*drop + drop/2
		switch {
		case s.warp < 0.85: // streaks
			for k := range 5 {
				f := 1 + (1-s.warp)*float64(k)*0.09
				c.plot(mx+(x-mx)*f, my+(y-my)*f, '.', rgb{3, 3, 5}.at(1))
			}
		case (i+int(s.t*3))%29 == 0:
			c.plot(x, y, '+', rgb{3, 3, 3}.at(1))
		default:
			c.plot(x, y, '.', rgb{2, 2, 3}.at(0.8))
		}
	}
}

func (s starMap) orbits(c *camera, n int) {
	circle := func(r float64, color rgb) {
		for _, p := range unitCircle {
			c.orbit(p[0]*r, 0, p[1]*r, color)
		}
	}
	switch {
	case n == 0:
	case s.area == homeArea:
		circle(10.5, rgb{1, 2, 4})
		circle(8, rgb{2, 1, 4})
	case s.area == topicsArea:
		circle(9, rgb{2, 4, 4})
	case s.area == yearsArea:
		circle(11, rgb{2, 2, 4})
	default:
		for k := range (n - 1) * 20 {
			x, y, z := helix(float64(k) / 20)
			c.orbit(x, y, z, rgb{2, 2, 4})
		}
		for k := range 60 {
			c.orbit(0, s.lift+8-float64(k)*0.3, 0, rgb{4, 3, 0})
		}
	}
}

// sphere draws a shaded ball. The sun glows, the planets are lit by the sun.
func (s starMap) sphere(c *camera, p spot, r float64, color rgb, vx, vy, vz float64, on, sun bool) {
	const ramp = ".:-=+*#%@"
	rx := r * p.s
	ry := rx / 2
	if rx < 1 {
		c.plot(p.x, p.y, '*', color.at(0.9))
		return
	}
	length := math.Max(math.Sqrt(vx*vx+vy*vy+vz*vz), 1)
	lx, ly, lz := -vx/length, -vy/length, -vz/length
	glow := 0.0
	if on {
		glow = 0.15
	}
	// Only the cells on the screen.
	for row := max(int(math.Floor(p.y-ry)), 0); row < c.rows && float64(row) <= p.y+ry; row++ {
		w := (float64(row) - p.y) / ry
		for col := max(int(math.Floor(p.x-rx)), 0); col < c.w && float64(col) <= p.x+rx; col++ {
			u := (float64(col) - p.x) / rx
			d := u*u + w*w
			if d > 1.02 {
				continue
			}
			nz := math.Sqrt(math.Max(0, 1-d))
			var lit, band float64
			if sun {
				lit = 0.55 + 0.25*math.Sin(u*7+s.t*2+math.Sin(w*5-s.t)) + 0.2*nz
			} else {
				lit = math.Max(0, u*lx-w*ly-nz*lz)*0.6 + math.Max(0, -u*0.45-w*0.55+nz*0.7)*0.45 + 0.08 + glow
				if math.Sin(w*4+u*2+s.t*0.9) > 0.75 { // the planet turns
					band = -0.1
				}
			}
			level := min(max(int((lit+band)*8.5), 0), len(ramp)-1)
			c.set(col, row, rune(ramp[level]), color.at(0.3+lit*0.85))
		}
	}
}

// card draws the areas on top and the selection below the scene.
func (s starMap) card(c *camera, planets []planet) {
	col := 2
	for i, name := range []string{"1 HOME", "2 YEARS", "3 ESSAYS", "4 READING"} {
		label, color := " "+name+" ", white.at(0.6)
		if i == s.area {
			label, color = "["+name+"]", yellow.at(1)
		}
		c.text(col, 0, label, color)
		*s.hits = append(*s.hits, tap{kind: tapArea, idx: i, x0: col, x1: col + len(label)})
		col += len(label) + 1
	}
	top, dim := c.rows, rgb{2, 2, 3}.at(1)
	c.text(0, top, strings.Repeat("-", c.w), dim)
	help := "a/d choose"
	if s.pick < len(planets) {
		p := planets[s.pick]
		c.text(2, top+1, clip(p.title, c.w-22), p.color.at(1))
		switch {
		case p.gate > 0 || p.year > 0:
			c.text(c.w-16, top+1, "[ Enter: fly ]", yellow.at(1))
		case p.open != nil:
			c.text(c.w-17, top+1, "[ Enter: read ]", yellow.at(1))
		}
		c.text(2, top+2, clip(p.info[0], c.w-4), white.at(0.8))
		c.text(2, top+3, clip(p.info[1], c.w-4), white.at(0.6))
		help += " (" + strconv.Itoa(s.pick+1) + "/" + strconv.Itoa(len(planets)) + ")"
	}
	if s.area == yearsArea && s.inYear {
		s.timeline(c, top+4)
		help += "  w/s year"
	}
	help += "  Enter read  1-4 area  drag turn  +/- zoom  q quit"
	if s.every == 0 {
		help = "Paused. Press a key."
	}
	{
		hintFor := s.area
		if s.area == yearsArea && !s.inYear {
			hintFor = 4
		}
		hint := []string{
			"a/d = next planet, Enter = read or fly to YEARS, ESSAYS and READING LIST",
			"a/d = next planet, also into the next year, w/s = jump a year, Enter = read, Esc = home",
			"a/d = next essay, Enter = read, Esc = home",
			"a/d = next topic, Enter = read, Esc = home",
			"a/d = next year, Enter = fly into the year, Esc = home",
		}[hintFor]
		c.text(max((c.w-len(hint))/2, 0), top-1, clip(hint, c.w), yellow.at(1))
	}
	c.text(2, c.h-1, clip(help, c.w-3), white.at(0.5))
}

// timeline shows as many years as fit, with the current one among them.
func (s starMap) timeline(c *camera, row int) {
	fits := (c.w - 4) / 7
	first := max(0, min(s.year-fits/2, len(s.sky.years)-fits))
	col := 2
	for i := first; i < len(s.sky.years) && i < first+fits; i++ {
		label, color := " "+s.sky.years[i]+" ", rgb{2, 2, 3}.at(1)
		if i == s.year {
			label, color = "["+s.sky.years[i]+"]", yellow.at(1)
		}
		c.text(col, row, label, color)
		*s.hits = append(*s.hits, tap{kind: tapYear, idx: i, x0: col, x1: col + 6, row: row})
		col += 7
	}
}
