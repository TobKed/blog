package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const (
	fov = math.Pi / 3
	// Light to dense: near walls are dense.
	shades = ".:-=+*#"
)

type rgb struct{ r, g, b float64 } // 0..5, the steps of the 256-color cube

var (
	warm   = rgb{5, 2.6, 1} // west and east faces
	cool   = rgb{1, 3, 5}   // north and south faces
	white  = rgb{5, 5, 5}
	yellow = rgb{5, 5, 0}
	red    = rgb{5, 0, 0}
	green  = rgb{0, 5, 2}
	cyan   = rgb{1, 5, 5}
	violet = rgb{3, 1, 5}
)

// at returns the 256-color index of c at brightness f.
func (c rgb) at(f float64) uint8 {
	step := func(v float64) int { return int(math.Round(min(max(v*f, 0), 5))) }
	return uint8(16 + 36*step(c.r) + 6*step(c.g) + step(c.b))
}

type canvas struct {
	w, h   int
	chars  []rune
	colors []uint8
}

func newCanvas(w, h int) canvas {
	c := canvas{w: w, h: h, chars: make([]rune, w*h), colors: make([]uint8, w*h)}
	for i := range c.chars {
		c.chars[i] = ' '
	}
	return c
}

func (c *canvas) set(col, row int, ch rune, color uint8) {
	if col >= 0 && col < c.w && row >= 0 && row < c.h {
		c.chars[row*c.w+col], c.colors[row*c.w+col] = ch, color
	}
}

// foreground holds the escape code of each color.
var foreground = func() (codes [256]string) {
	for i := range codes {
		codes[i] = "\x1b[38;5;" + strconv.Itoa(i) + "m"
	}
	return
}()

const reset = "\x1b[0m"

// String writes a color code only where the color changes.
func (c *canvas) String() string {
	var b strings.Builder
	b.Grow(c.w * c.h * 4)
	for row := range c.h {
		last := -1
		for i := row * c.w; i < (row+1)*c.w; i++ {
			if c.chars[i] != ' ' && int(c.colors[i]) != last {
				last = int(c.colors[i])
				b.WriteString(foreground[last])
			}
			b.WriteRune(c.chars[i])
		}
		b.WriteString(reset + "\n")
	}
	return b.String()
}

// noise is a fixed pseudo-random number for a pair of integers.
func noise(a, b int) int {
	n := uint32(a)*374761393 + uint32(b)*668265263
	n = (n ^ n>>13) * 1274126177
	return int((n ^ n>>16) >> 1)
}

func frac(v float64) float64 { return v - math.Floor(v) }

type hit struct {
	dist   float64
	mx, my int
	side   bool    // a north or south face
	u      float64 // position along the face, 0..1
}

// plane identifies the flat surface that a ray hit.
func (h hit) plane() [2]int {
	if h.side {
		return [2]int{1, h.my}
	}
	return [2]int{0, h.mx}
}

// cast follows a ray to the first wall.
func cast(x, y, angle float64) hit {
	dx, dy := math.Cos(angle), math.Sin(angle)
	mx, my := int(x), int(y)
	ddx, ddy := math.Abs(1/dx), math.Abs(1/dy)
	sx, sy := 1, 1
	tx, ty := (float64(mx+1)-x)*ddx, (float64(my+1)-y)*ddy
	if dx < 0 {
		sx, tx = -1, (x-float64(mx))*ddx
	}
	if dy < 0 {
		sy, ty = -1, (y-float64(my))*ddy
	}
	for {
		var dist float64
		side := ty < tx
		if side {
			dist, ty, my = ty, ty+ddy, my+sy
		} else {
			dist, tx, mx = tx, tx+ddx, mx+sx
		}
		if maze[my][mx] == '#' {
			u := frac(y + dist*dy)
			if side {
				u = frac(x + dist*dx)
			}
			return hit{dist, mx, my, side, u}
		}
	}
}

// view holds the projection of one frame.
type view struct {
	canvas
	scale   float64 // rows of a wall at distance 1
	plane   float64
	horizon float64
	depth   []float64 // wall distance per column
}

func (g game) frame() string {
	w, h := g.width, g.height-1
	if w < 20 || h < 8 {
		return "Make the terminal larger. q quits."
	}
	plane := math.Tan(fov / 2)
	v := view{
		canvas: newCanvas(w, h),
		// A cell is about twice as tall as it is wide.
		scale:   float64(w) / (2 * plane) / 2,
		plane:   plane,
		horizon: float64(h) / 2,
		depth:   make([]float64, w),
	}
	// Head bob while walking.
	v.horizon += []float64{0, 0.7, 0, -0.7}[g.steps%4]

	previous := cast(g.x, g.y, g.angle+v.offset(-1))
	for col := range w {
		offset := v.offset(col)
		ray := cast(g.x, g.y, g.angle+offset)
		v.depth[col] = ray.dist * math.Cos(offset) // no fisheye
		wall := v.scale / math.Max(v.depth[col], 0.05)
		top, bottom := v.horizon-wall/2, v.horizon+wall/2
		cos, sin := math.Cos(g.angle+offset), math.Sin(g.angle+offset)
		straight := math.Cos(offset)
		for row := range h {
			switch r := float64(row) + 0.5; {
			case r < top:
				g.sky(&v, col, row, offset)
			case r >= bottom:
				g.floor(&v, col, row, cos, sin, straight)
			default:
				g.wall(&v, col, row, ray, previous, (r-top)/wall, wall)
			}
		}
		previous = ray
	}
	g.sprites(&v)
	if g.showMap {
		g.drawMap(&v.canvas)
	}
	return v.String() + g.status(w)
}

// offset is the angle between the view direction and the ray of a column.
func (v *view) offset(col int) float64 {
	return math.Atan((2*(float64(col)+0.5)/float64(v.w) - 1) * v.plane)
}

func (g game) sky(v *view, col, row int, offset float64) {
	// Stars are fixed to compass directions, so they move when the player turns.
	turns := frac((g.angle + offset) / (2 * math.Pi))
	x := int(turns * 2 * math.Pi * float64(v.w) / fov)
	moonX, moonY := (turns-0.07)*40, (float64(row)-v.horizon/3)/2.2
	if d := math.Hypot(moonX, moonY); d < 1 {
		v.set(col, row, '@', rgb{5, 5, 3}.at(1.1-d/2))
		return
	}
	if n := noise(x, row); n%47 == 0 {
		ch, bright := '.', 0.5
		if (g.tick/3+n/47)%23 == 0 { // twinkle
			ch, bright = '+', 1
		}
		v.set(col, row, ch, white.at(bright))
	}
}

func (g game) floor(v *view, col, row int, cos, sin, straight float64) {
	below := float64(row) + 0.5 - v.horizon
	if below <= 0 {
		return
	}
	dist := v.scale / (2 * below) / straight
	x, y := g.x+dist*cos, g.y+dist*sin
	light := 1 / (1 + dist*0.35)
	edge := min(0.03+dist*0.01, 0.12)
	switch {
	case frac(x) < edge || frac(y) < edge:
		v.set(col, row, '+', violet.at(0.4+light))
	case (int(math.Floor(x))+int(math.Floor(y)))%2 == 0:
		v.set(col, row, '=', violet.at(0.25+light*0.7))
	default:
		v.set(col, row, '.', violet.at(0.2+light*0.3))
	}
}

// wall draws one cell of a wall. height is the wall height in rows and down is
// the position inside it, 0..1.
func (g game) wall(v *view, col, row int, ray, previous hit, down, height float64) {
	base := warm
	if ray.side {
		base = cool
	}
	light := 1.25 / (1 + v.depth[col]*0.28)
	rowSize := 1 / height

	// Corners are bright lines, joints between blocks are dim.
	if ray.plane() != previous.plane() {
		v.set(col, row, '|', white.at(0.3+light))
		return
	}
	if down < rowSize || down >= 1-rowSize {
		v.set(col, row, '=', base.at(0.4+light))
		return
	}
	if ray.mx != previous.mx || ray.my != previous.my {
		v.set(col, row, '!', base.at(light*0.5))
		return
	}

	// A torch on some of the faces.
	if noise(ray.mx*31+ray.my, int(ray.plane()[0]))%4 == 0 && height > 5 {
		x := math.Abs(ray.u - 0.5)
		flicker := noise(g.tick/2, ray.mx*17+ray.my+int(down*height)*5+col)
		switch {
		case x < 0.07 && down > 0.2 && down < 0.42:
			v.set(col, row, rune("^*\"'&"[flicker%5]), []rgb{yellow, {5, 3, 0}, red}[flicker/5%3].at(1))
			return
		case x < 0.035 && down >= 0.42 && down < 0.62:
			v.set(col, row, 'H', rgb{3, 2, 1}.at(1))
			return
		case x < 0.24 && down > 0.1 && down < 0.7:
			light *= 1.35 // glow
		}
	}

	// Bricks, when the wall is near enough to show them.
	if height > 10 {
		course := down * 4
		shifted := ray.u*2 + 0.5*float64(int(course)%2)
		if frac(course) < 4*rowSize {
			v.set(col, row, '_', base.at(light*0.45))
			return
		}
		if frac(shifted) < 0.07 {
			v.set(col, row, '|', base.at(light*0.45))
			return
		}
	}

	level := int(math.Round(min(light, 1) * float64(len(shades)-1)))
	v.set(col, row, rune(shades[level]), base.at(light))
}

type sprite struct {
	at            point
	size, lift    float64 // fractions of the wall height; lift is above the floor
	pixel         func(x, y float64) (byte, rgb)
	distanceAhead float64
}

func art(lines []string, colors func(ch byte) rgb) func(x, y float64) (byte, rgb) {
	return func(x, y float64) (byte, rgb) {
		line := lines[int(y*float64(len(lines)))]
		ch := line[int(x*float64(len(line)))]
		return ch, colors(ch)
	}
}

var ghostArt = []string{
	"    .####.    ",
	"  .########.  ",
	" ############ ",
	" ##(O)##(O)## ",
	"##############",
	"##############",
	"##############",
	"##' '##' '##' ",
}

var gemArt = []string{
	"  /\\  ",
	" /##\\ ",
	"<####>",
	" \\##/ ",
	"  \\/  ",
}

func (g game) sprites(v *view) {
	pulse := math.Sin(float64(g.tick) / 4)
	all := []sprite{{
		at: g.ghost, size: 0.65, lift: 0.18 + 0.06*pulse,
		pixel: art(ghostArt, func(ch byte) rgb {
			if ch == 'O' {
				return red
			}
			return white
		}),
	}}
	for i, p := range g.gems {
		spin := math.Abs(math.Cos(float64(g.tick)/5 + float64(i)))
		face := art(gemArt, func(byte) rgb { return cyan })
		all = append(all, sprite{
			at: p, size: 0.3, lift: 0.2 + 0.05*pulse,
			pixel: func(x, y float64) (byte, rgb) {
				// Squeeze the art to look like a turn.
				x = (x-0.5)/max(spin, 0.25) + 0.5
				if x < 0 || x >= 1 {
					return ' ', cyan
				}
				return face(x, y)
			},
		})
	}
	// The exit portal opens when all gems are collected.
	all = append(all, sprite{
		at: point{14.5, 14.5}, size: 0.85,
		pixel: func(x, y float64) (byte, rgb) {
			r := math.Hypot(x*2-1, y*2-1)
			if r > 1 {
				return ' ', green
			}
			color, phase := green, r*5-float64(g.tick)*0.3
			if len(g.gems) > 0 {
				color, phase = red, r*3
			}
			return " .oO@"[(int(math.Floor(phase))%5+5)%5], color
		},
	})

	for i := range all {
		dx, dy := all[i].at.x-g.x, all[i].at.y-g.y
		all[i].distanceAhead = dx*math.Cos(g.angle) + dy*math.Sin(g.angle)
	}
	// Far to near.
	slices.SortFunc(all, func(a, b sprite) int { return cmp.Compare(b.distanceAhead, a.distanceAhead) })

	for _, s := range all {
		d := s.distanceAhead
		if d < 0.2 {
			continue
		}
		side := -(s.at.x-g.x)*math.Sin(g.angle) + (s.at.y-g.y)*math.Cos(g.angle)
		center := (side/d/v.plane + 1) * float64(v.w) / 2
		wall := v.scale / d
		height := wall * s.size
		width := height * 2
		bottom := v.horizon + wall/2 - wall*s.lift
		light := min(1.4/(1+d*0.25)+0.15, 1)
		for col := max(int(center-width/2), 0); col < v.w && float64(col)+0.5 < center+width/2; col++ {
			x := (float64(col) + 0.5 - center + width/2) / width
			if x < 0 || d >= v.depth[col] {
				continue
			}
			for row := max(int(bottom-height), 0); row < v.h && float64(row)+0.5 < bottom; row++ {
				y := (float64(row) + 0.5 - bottom + height) / height
				if y < 0 {
					continue
				}
				if ch, color := s.pixel(x, y); ch != ' ' {
					v.set(col, row, rune(ch), color.at(light))
				}
			}
		}
	}
}

// drawMap puts the maze, the player, the gems and the ghost in the top left corner.
func (g game) drawMap(c *canvas) {
	for y, line := range maze {
		for x := range len(line) {
			c.set(x, y, rune(line[x]), white.at(0.5))
		}
		c.set(len(line), y, ' ', 0)
	}
	for _, p := range g.gems {
		c.set(int(p.x), int(p.y), '*', cyan.at(1))
	}
	c.set(int(g.ghost.x), int(g.ghost.y), 'G', red.at(1))
	quarter := int(math.Round(g.angle/(math.Pi/2))) % 4
	c.set(int(g.x), int(g.y), rune(">v<^"[(quarter+4)%4]), yellow.at(1))
}

// status is one line in one color.
func (g game) status(w int) string {
	got := len(gemSpots) - len(g.gems)
	text, color := fmt.Sprintf(" Gems %d/%d. Find the gems, then the exit. w/s/a/d, m map, q quit", got, len(gemSpots)), yellow
	switch {
	case g.won:
		text, color = " You escaped! r: play again, q: quit", green
	case g.scare > 0:
		text, color = " BOO! The ghost sent you back to the start.", red
	case !g.ticking:
		text, color = " Paused. Press a key.", white
	case got == len(gemSpots):
		text, color = " The portal is open. Find it! w/s/a/d, m map, q quit", green
	}
	return foreground[color.at(1)] + text[:min(w, len(text))] + reset
}
