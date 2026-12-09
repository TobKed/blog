package main

import (
	"fmt"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"charm.land/lipgloss/v2"
)

// planet is one thing to select on the star map.
type planet struct {
	label, title string
	info         [2]string
	color        rgb
	radius       float64
	saturn       bool
	open         *post // what Enter shows
	gate         int   // 1 + the area that Enter flies to, 0 for none
}

// galaxy is the content of the star map, built once and shared by all sessions.
type galaxy struct {
	home   []planet // the first is the sun in the middle
	years  []string
	byYear [][]planet
	essays []planet // newest first
}

var kinds = map[string]struct {
	name   string
	color  rgb
	radius float64
}{
	"roundup": {"monthly links", rgb{1, 5, 2}, 0.75},
	"summary": {"year summary", rgb{5, 1, 4}, 1.15},
	"essay":   {"essay", rgb{5, 5, 1}, 1},
}

// kindOf mirrors the theme's post-kind.html.
func kindOf(p post) string {
	if _, ok := kinds[p.Kind]; ok {
		return p.Kind
	}
	switch {
	case strings.HasSuffix(p.Slug, "-links"):
		return "roundup"
	case strings.HasSuffix(p.Slug, "-summary"):
		return "summary"
	}
	return "essay"
}

// printable keeps only characters that take one terminal cell.
func printable(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r < 0x7f && unicode.IsPrint(r):
			return r
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsPrint(r) && lipgloss.Width(string(r)) == 1:
			return r
		}
		return -1
	}, s)
}

func newPlanet(p post) planet {
	kind := kindOf(p)
	k := kinds[kind]
	label := "essay"
	switch kind {
	case "summary":
		label = "YEAR"
	case "roundup":
		if t, err := time.Parse("2006-01-02", p.day()); err == nil {
			label = strings.ToUpper(t.Format("Jan"))
		}
	}
	return planet{
		label: label,
		title: printable(p.Title),
		info: [2]string{
			fmt.Sprintf("%s   %s   %d words", p.day(), k.name, len(strings.Fields(p.Body))),
			printable(p.Summary),
		},
		color:  k.color,
		radius: k.radius,
		saturn: kind == "summary",
		open:   &p,
	}
}

func newGalaxy(all []post) *galaxy {
	g := &galaxy{}
	var about, links *post
	var posts []post
	for _, p := range all {
		switch {
		case !p.page:
			posts = append(posts, p)
		case p.Layout == "about":
			about = &p
		case len(p.subpages) > 0:
			links = &p
		}
	}
	// Oldest first, so months go around the sun in order.
	sort.SliceStable(posts, func(i, j int) bool { return posts[i].Date < posts[j].Date })
	for _, p := range posts {
		year := p.Date[:min(4, len(p.Date))]
		if n := len(g.years); n == 0 || g.years[n-1] != year {
			g.years = append(g.years, year)
			g.byYear = append(g.byYear, nil)
		}
		g.byYear[len(g.byYear)-1] = append(g.byYear[len(g.byYear)-1], newPlanet(p))
	}
	for _, p := range slices.Backward(posts) {
		if kindOf(p) == "essay" {
			e := newPlanet(p)
			title := []rune(e.title)
			if len(title) > 20 {
				title = append(title[:17], []rune("...")...)
			}
			e.label = p.Date[:min(4, len(p.Date))] + " " + string(title)
			g.essays = append(g.essays, e)
		}
	}
	g.home = homePlanets(about, links)
	var count int
	for _, y := range g.byYear {
		count += len(y)
	}
	gates := []planet{
		{label: "YEARS", title: "Posts by year", color: rgb{5, 2, 4}, radius: 1.5, saturn: true, gate: yearsArea + 1,
			info: [2]string{strconv.Itoa(count) + " posts, one ring of planets for each year", "Enter flies there. Then w/s changes the year."}},
		{label: "ESSAYS", title: "Essays", color: rgb{3, 5, 2}, radius: 1.5, saturn: true, gate: essaysArea + 1,
			info: [2]string{strconv.Itoa(len(g.essays)) + " essays, a spiral from the newest down", "Enter flies there."}},
	}
	g.home = slices.Insert(g.home, 1, gates...)
	return g
}

func homePlanets(about, links *post) []planet {
	sun := planet{label: "ABOUT ME", title: "About me", color: rgb{5, 3, 0}, radius: 2.3, open: about}
	home := []planet{sun}
	add := func(label, title, info string, color rgb, open *post) {
		home = append(home, planet{label: label, title: printable(title), info: [2]string{printable(info), ""}, color: color, radius: 0.85, open: open})
	}
	if links != nil {
		add("links", links.Title, "Curated topic pages", rgb{2, 5, 5}, links)
	}
	if about == nil {
		return home
	}
	home[0].title = printable(about.Name)
	home[0].info = [2]string{"About me, talks, certificates and contact", ""}
	card := func(title string, body *strings.Builder) *post {
		return &post{Title: title, Body: body.String(), Path: about.Path, page: true}
	}
	if len(about.Talks) > 0 {
		var b strings.Builder
		for _, t := range about.Talks {
			fmt.Fprintf(&b, "- **%s**: %s, %s", t.Title, t.Where, t.When)
			if t.URL != "" {
				fmt.Fprintf(&b, " %s", absURL(t.URL))
			}
			b.WriteString("\n")
		}
		add("talks", "Talks", strconv.Itoa(len(about.Talks))+" entries", rgb{2, 4, 5}, card("Talks", &b))
	}
	if len(about.Certifications) > 0 {
		var b strings.Builder
		for _, c := range about.Certifications {
			fmt.Fprintf(&b, "- %v **%s**: %s\n", c.Year, c.Name, c.Issuer)
		}
		add("certs", "Certifications", strconv.Itoa(len(about.Certifications))+" certifications", rgb{4, 4, 5}, card("Certifications", &b))
	}
	colors := []rgb{{5, 2, 2}, {4, 4, 4}, {1, 3, 5}, {2, 5, 3}, {5, 4, 2}, {5, 3, 1}, {4, 2, 5}}
	for i, s := range about.social {
		url, shown := absURL(s.URL), absURL(s.URL)
		if addr, ok := strings.CutPrefix(url, "mailto:"); ok {
			url, shown = addr, "`"+addr+"`" // glamour would print an autolinked address twice
		}
		var b strings.Builder
		b.WriteString(shown + "\n")
		add(strings.ToLower(s.Name), s.Name, url, colors[i%len(colors)], card(s.Name, &b))
	}
	return home
}
