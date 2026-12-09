package main

import "math"

// introLen is how long the flight through the stars lasts, in seconds.
const introLen = 3.4

// hintFor is how long the help for new visitors stays, after the intro.
const hintFor = 14.0

// flight is the intro: the camera flies through the stars and slows down.
func (s starMap) flight() string {
	w, h := s.width, s.height
	c := newCanvas(w, h)
	p := min(max(1-s.intro/introLen, 0), 1)
	travelled := 7 * (1 - (1-p)*(1-p))
	speed := 1 - p
	mx, my := float64(w)/2, float64(h)/2
	reach := float64(w) * 0.62
	for i := range 280 {
		sin, cos := math.Sincos(float64(i) * 2.399)
		phase := float64(noise(i, 7)%1000) / 1000
		u := math.Mod(phase+travelled*(0.45+float64(i%5)*0.14), 1)
		trail := 0.01 + 0.11*speed
		for k := 0; k <= 7; k++ {
			at := u - trail*float64(k)/7
			if at < 0 {
				break
			}
			r := math.Pow(at, 2.2) * reach
			ch := '·'
			switch {
			case k == 0 && u > 0.55:
				ch = '*'
			case k == 0:
				ch = '+'
			case k < 4:
				ch = '.'
			}
			c.set(int(mx+cos*r+0.5), int(my+sin*r*0.5+0.5), ch, rgb{3, 3, 5}.at(0.35+at*1.2-float64(k)*0.07))
		}
	}
	title, sub := "B L O G   S T A R   M A P", "tobked.dev   -   any key skips"
	shown := min(max(int((p-0.25)/0.45*float64(len(title))), 0), len(title))
	c.text(w/2-len(title)/2, h/2, title[:shown], yellow.at(1))
	if p > 0.7 {
		c.text(w/2-len(sub)/2, h/2+2, sub, white.at(0.5))
	}
	return c.String()
}
