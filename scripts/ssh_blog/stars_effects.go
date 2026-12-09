// Decorations of the star map. Only a few players are allowed at a time, so
// every frame can afford them.
package main

import "math"

// nebula paints faint clouds that drift as the camera turns.
func (s starMap) nebula(c *camera) {
	turn := (s.yaw + s.turn) * 18
	for row := range c.rows {
		y := float64(row)
		for col := range c.w {
			x := float64(col) + turn
			v := math.Sin(x*0.061+math.Sin(y*0.13)*1.7) + math.Sin(y*0.21-x*0.023+s.t*0.05) + math.Sin((x+y*2)*0.037)
			if v < 1.5 && v > -2.3 {
				continue
			}
			// The grain is fixed to the sky, so it turns with the clouds.
			grain := noise(col+int(turn), row)
			switch {
			case v > 2.35 && grain%4 == 0:
				c.set(col, row, ':', rgb{2, 0, 3}.at(1))
			case v > 1.5 && grain%7 == 0:
				c.set(col, row, '·', rgb{1, 0, 2}.at(1))
			case v < -2.3 && grain%6 == 0:
				c.set(col, row, '·', rgb{0, 1, 2}.at(1))
			}
		}
	}
}

// meteor crosses the sky every few seconds.
func (s starMap) meteor(c *camera) {
	const every, lasts = 5.0, 0.9
	n := int(s.t / every)
	age := (s.t - float64(n)*every) / lasts
	if age > 1 || n == 0 {
		return
	}
	dir := float64(1 - 2*(noise(n, 3)%2))
	x := float64(noise(n, 1)%c.w) + dir*age*30
	y := float64(noise(n, 2)%max(c.rows/2, 1)) + age*7
	for k, ch := range []rune{'@', '*', '+', '-', '·', '·'} {
		back := float64(k)
		c.plot(x-dir*back*1.7, y-back*0.4, ch, rgb{5, 5, 4}.at(1.1-back*0.16))
	}
}

// belt is a ring of rocks that circles outside the planets of a year.
func (s starMap) belt(c *camera) {
	for i := range 170 {
		a := float64(i)*2.399 + s.t*0.05
		r := 14.2 + float64(i%7)*0.22
		sin, cos := math.Sincos(a)
		if p, ok := c.project(c.view(sin*r*s.warp, float64(i%5-2)*0.15, -cos*r*s.warp)); ok {
			ch := '·'
			if i%11 == 0 {
				ch = 'o'
			}
			c.plot(p.x, p.y, ch, rgb{3, 2, 2}.at(min(max(26/(c.zoom+p.z), 0.4), 1.3)))
		}
	}
}

// corona is the flickering light around a sun of radius rx.
func (s starMap) corona(c *camera, p spot, rx float64) {
	for i := range 72 {
		a := float64(i) / 72 * 2 * math.Pi
		length := 0.18 + 0.32*math.Abs(math.Sin(a*5+s.t*1.3)*math.Sin(a*3-s.t*0.9))
		sin, cos := math.Sincos(a)
		for f := 1.12; f < 1.12+length; f += 0.14 {
			ch := ':'
			if f > 1.3 {
				ch = '·'
			}
			c.plot(p.x+cos*rx*f, p.y+sin*rx*f/2, ch, rgb{5, 2, 0}.at(1.5-f*0.5))
		}
	}
}

// halo is the ring of light around the selected planet.
func (s starMap) halo(c *camera, p spot, rx float64, color rgb) {
	for i := range 28 {
		a := float64(i)/28*2*math.Pi + s.t*0.8
		sin, cos := math.Sincos(a)
		c.plot(p.x+cos*(rx*1.3+1), p.y+sin*(rx*0.65+0.6), '·', color.at(0.8))
	}
}

// moons circle a planet, each with a short trail. They pass behind it.
func (s starMap) moons(c *camera, p spot, rx float64, count, seed int, behind bool) {
	for m := range count {
		speed := 1.4 + float64(m)*0.7
		for k := range 4 {
			a := s.t*speed - float64(k)*0.22 + float64(seed+m*2)
			sin, cos := math.Sincos(a)
			if (sin < 0) != behind {
				continue
			}
			ch, bright := 'o', 1.0
			if k > 0 {
				ch, bright = '·', 0.8-float64(k)*0.15
			}
			reach := rx + 3 + float64(m)*2
			c.plot(p.x+cos*reach, p.y+sin*(reach*0.28)+cos*float64(m)*0.8, ch, white.at(bright))
		}
	}
}
