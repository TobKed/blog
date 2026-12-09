package main

import "testing"

func BenchmarkStarsFrame(b *testing.B) {
	s := skyAt(b, testSite(b), 160, 50)
	for area, name := range []string{"home", "years", "essays"} {
		s.travel(area, len(s.sky.years)-1)
		s.settle(1)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				s.t += 0.08
				s.frame()
			}
		})
	}
}

// Frames at the largest size the server allows.
func BenchmarkGameFrame(b *testing.B) {
	g := sized(160, 50)
	b.ReportAllocs()
	for b.Loop() {
		g.tick++
		g.frame()
	}
}
