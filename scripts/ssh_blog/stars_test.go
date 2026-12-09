package main

import (
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	gossh "golang.org/x/crypto/ssh"
)

// testSite is the real blog, so the map is tested with its real content.
func testSite(t testing.TB) []post {
	posts, err := loadSite("../..")
	if err != nil {
		t.Fatal(err)
	}
	return posts
}

func skyAt(t testing.TB, posts []post, w, h int) starMap {
	m, _ := newStarMap(newGalaxy(posts)).Update(tea.WindowSizeMsg{Width: w, Height: h})
	s := m.(starMap)
	s.intro = 0
	return s
}

func send(s starMap, msg tea.Msg) starMap {
	m, _ := s.Update(msg)
	return m.(starMap)
}

func keyPress(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	}
	return tea.KeyPressMsg{Code: []rune(name)[0], Text: name}
}

// fly runs the animation until it opens the selection or stops.
func fly(s starMap) starMap {
	for range 100 {
		if s.reading() || s.every == 0 {
			break
		}
		s = send(s, starTick{s.loop})
	}
	return s
}

func TestGalaxyContent(t *testing.T) {
	posts := testSite(t)
	g := newGalaxy(posts)
	var inYears, blog int
	for _, y := range g.byYear {
		inYears += len(y)
	}
	for _, p := range posts {
		if !p.page {
			blog++
		}
	}
	if inYears != blog || len(g.years) < 8 || len(g.essays) == 0 {
		t.Fatalf("%d of %d posts in %d years, %d essays", inYears, blog, len(g.years), len(g.essays))
	}
	labels := map[string]bool{}
	for _, p := range g.home {
		labels[p.label] = true
		if p.open == nil && p.gate == 0 {
			t.Errorf("%s opens nothing", p.label)
		}
	}
	for _, want := range []string{"ABOUT ME", "links", "talks", "certs", "email", "github", "linkedin"} {
		if !labels[want] {
			t.Errorf("no %q on the home map", want)
		}
	}
}

func TestStarsFrameSize(t *testing.T) {
	posts := testSite(t)
	for _, size := range [][2]int{{60, 20}, {80, 24}, {160, 50}} {
		s := skyAt(t, posts, size[0], size[1])
		for range 3 {
			lines := strings.Split(sgr.ReplaceAllString(s.frame(), ""), "\n")
			if len(lines) != size[1] {
				t.Fatalf("%v: %d lines", size, len(lines))
			}
			for _, l := range lines {
				if len([]rune(l)) != size[0] {
					t.Fatalf("%v: %d columns: %q", size, len([]rune(l)), l)
				}
			}
			s.warp, s.every = 1, 0
		}
	}
}

func TestStarsEveryPlanetRenders(t *testing.T) {
	posts := testSite(t)
	s := skyAt(t, posts, 100, 36)
	for area := range 3 {
		for year := range s.sky.years {
			s.travel(area, year)
			for i := range s.planets() {
				s.pick = i
				s.settle(1)
				for _, dive := range []float64{0, 0.5, 0.9} {
					s.dive = dive
					s.frame()
				}
			}
		}
	}
}

func TestStarsOpenAndReturn(t *testing.T) {
	posts := testSite(t)
	s := skyAt(t, posts, 100, 36)
	s = send(send(send(s, keyPress("3")), keyPress("d")), keyPress("enter"))
	s = fly(s)
	if s.reader.reading == nil || s.reader.reading.Title != s.sky.essays[1].open.Title {
		t.Fatal("did not open the second essay")
	}
	if !strings.Contains(sgr.ReplaceAllString(s.View().Content, ""), "scroll") || s.View().MouseMode != tea.MouseModeNone {
		t.Fatal("not the reader view")
	}
	s = send(s, keyPress("q"))
	if s.reading() || s.pick != 1 || s.area != essaysArea || s.every != starsFast {
		t.Fatalf("not back on the same planet: pick %d area %d", s.pick, s.area)
	}
	// The links page opens its list of topic pages.
	s = send(s, keyPress("1"))
	for s.sky.home[s.pick].label != "links" {
		s = send(s, keyPress("d"))
	}
	s = fly(send(s, keyPress("enter")))
	if s.reader.sublist == nil {
		t.Fatal("no list of topic pages")
	}
	if s = send(s, keyPress("q")); s.reading() {
		t.Fatal("did not leave the topic pages")
	}
}

func TestStarsAnimationSlowsAndStops(t *testing.T) {
	s := skyAt(t, testSite(t), 100, 36)
	var slow bool
	var ticks int
	for s.every != 0 {
		s = send(s, starTick{s.loop})
		slow = slow || s.every == starsSlow
		if ticks++; ticks > int(2*starsPause/starsFast) {
			t.Fatal("never stopped")
		}
	}
	if !slow {
		t.Fatal("never slowed down")
	}
	m, cmd := s.Update(keyPress("d"))
	if s = m.(starMap); cmd == nil || s.every != starsFast {
		t.Fatal("a key did not restart the animation")
	}
	if _, cmd = s.Update(keyPress("d")); cmd != nil {
		t.Fatal("a second animation loop started")
	}
	if _, cmd = s.Update(starTick{s.loop - 1}); cmd != nil {
		t.Fatal("a replaced loop kept going")
	}
}

func TestStarsRandomInput(t *testing.T) {
	posts := testSite(t)
	s := skyAt(t, posts, 100, 36)
	keys := []string{"1", "2", "3", "a", "d", "w", "s", "j", "l", "i", "k", "+", "-", "0", "enter", "q", "esc"}
	r := rand.New(rand.NewPCG(1, 2))
	for range 4000 {
		var msg tea.Msg
		switch r.IntN(12) {
		case 0:
			msg = tea.WindowSizeMsg{Width: r.IntN(200), Height: r.IntN(60)}
		case 1:
			msg = tea.MouseClickMsg{X: r.IntN(100), Y: r.IntN(36)}
		case 2:
			msg = tea.MouseMotionMsg{X: r.IntN(100), Y: r.IntN(36)}
		case 3:
			msg = tea.MouseWheelMsg{Button: tea.MouseWheelUp}
		case 4, 5:
			msg = starTick{s.loop}
		default:
			msg = keyPress(keys[r.IntN(len(keys))])
		}
		s = send(s, msg)
		s.View()
		if math.IsNaN(s.yaw) || s.pick < 0 || (len(s.planets()) > 0 && s.pick >= len(s.planets())) {
			t.Fatalf("bad state: yaw %v pick %d", s.yaw, s.pick)
		}
	}
}

func TestStarsEmptyBlog(t *testing.T) {
	s := skyAt(t, nil, 80, 24)
	for _, k := range []string{"1", "enter", "2", "d", "w", "s", "enter", "3", "d", "a", "enter"} {
		s = fly(send(s, keyPress(k)))
		s.frame()
		if s.reading() {
			s = send(s, keyPress("q"))
		}
	}
}

func TestStarsOverSSH(t *testing.T) {
	posts := []post{{Title: "A first essay", Date: "2026-01-02", Slug: "first", Path: "/first/", Body: "Hello."}}
	sess, err := dial(t, "pilot", posts).NewSession()
	if err != nil {
		t.Fatal(err)
	}
	if err := sess.RequestPty("xterm-256color", 36, 100, gossh.TerminalModes{}); err != nil {
		t.Fatal(err)
	}
	out := &syncBuf{}
	sess.Stdout = out
	in, _ := sess.StdinPipe()
	if err := sess.Start("stars"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, out, "ABOUT ME")
	in.Write([]byte("3"))
	waitFor(t, out, "A first essay")
	in.Write([]byte("q"))
	if err := sess.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestSceneLimitKeepsTheBlogOpen(t *testing.T) {
	defer func(n int) { maxScenes = n }(maxScenes)
	maxScenes = 1
	client := dial(t, "crowd", []post{{Title: "Still readable", Date: "2026-01-01", Path: "/x/"}})
	start := func(command string) *syncBuf {
		sess, err := client.NewSession()
		if err != nil {
			t.Fatal(err)
		}
		if err := sess.RequestPty("xterm-256color", 36, 100, gossh.TerminalModes{}); err != nil {
			t.Fatal(err)
		}
		out := &syncBuf{}
		sess.Stdout, sess.Stderr = out, out
		sess.StdinPipe()
		if command == "" {
			err = sess.Shell()
		} else {
			err = sess.Start(command)
		}
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	waitFor(t, start("game"), "Find the gems")
	waitFor(t, start("stars"), "Too many players")
	waitFor(t, start(""), "Still readable")
}

func TestStarsIntro(t *testing.T) {
	posts := testSite(t)
	m, _ := newStarMap(newGalaxy(posts)).Update(tea.WindowSizeMsg{Width: 100, Height: 36})
	s := m.(starMap)
	s.intro = introLen * 0.3
	if !strings.Contains(sgr.ReplaceAllString(s.frame(), ""), "B L O G") {
		t.Fatal("no title in the intro")
	}
	for range 200 {
		s.t += 0.03
		s.intro -= 0.017
		s.frame()
	}
	s = skyAt(t, posts, 100, 36)
	s.intro = introLen
	s = send(s, keyPress("2"))
	if s.intro != 0 || s.area != homeArea {
		t.Fatal("a key must only skip the intro")
	}
	// The intro ends by itself, then the map flies out.
	s = skyAt(t, posts, 100, 36)
	s.intro = 0.05
	for range 3 {
		s = send(s, starTick{s.loop})
	}
	if s.intro > 0 || s.every == 0 {
		t.Fatal("intro did not end")
	}
}

func TestStarsClick(t *testing.T) {
	posts := testSite(t)
	s := skyAt(t, posts, 100, 36)
	s.warp = 1
	s.frame()
	var tab, planet *tap
	for i, h := range *s.hits {
		if h.kind == tapArea && h.idx == 2 {
			tab = &(*s.hits)[i]
		}
		if h.kind == tapPlanet && h.idx == 3 {
			planet = &(*s.hits)[i]
		}
	}
	if tab == nil || planet == nil {
		t.Fatal("the frame has no click targets")
	}
	click := func(s starMap, x, y int) starMap {
		s = send(s, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		return send(s, tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
	}
	s = click(s, planet.x0, planet.row)
	if s.pick != 3 || s.opening {
		t.Fatalf("a click selects, pick %d", s.pick)
	}
	s = click(s, planet.x0, planet.row)
	if !s.opening {
		t.Fatal("a click on the selection opens it")
	}
	s = skyAt(t, posts, 100, 36)
	s.frame()
	s = click(s, tab.x0, 0)
	if s.area != essaysArea {
		t.Fatal("a click on a tab changes the area")
	}
	// A drag turns the view and is no click. The sky follows the pointer.
	s = send(s, tea.MouseClickMsg{X: 50, Y: 10, Button: tea.MouseLeft})
	s = send(s, tea.MouseMotionMsg{X: 60, Y: 10})
	s = send(s, tea.MouseReleaseMsg{X: 60, Y: 10})
	if s.turn >= 0 || s.pick != 0 {
		t.Fatalf("drag right must turn the sky right, turn %v", s.turn)
	}
}

func TestStarsGateways(t *testing.T) {
	posts := testSite(t)
	s := skyAt(t, posts, 100, 36)
	s = send(s, keyPress("d"))
	if s.sky.home[s.pick].label != "YEARS" {
		t.Fatalf("the first gateway is %q", s.sky.home[s.pick].label)
	}
	s = fly(send(s, keyPress("enter")))
	if s.area != yearsArea || s.reading() || s.every == 0 {
		t.Fatalf("Enter on YEARS: area %d", s.area)
	}
	s = send(s, keyPress("esc"))
	if s.area != homeArea {
		t.Fatal("Esc must fly home")
	}
	s = send(send(s, keyPress("d")), keyPress("d"))
	s = fly(send(s, keyPress("enter")))
	if s.area != essaysArea {
		t.Fatalf("Enter on ESSAYS: area %d", s.area)
	}
}
