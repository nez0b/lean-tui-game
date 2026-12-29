package app

import (
	"fmt"
	"math"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// galaxy is the map of all courses.
type galaxy struct{ at int }

func newGalaxy(a *App) *galaxy {
	g := &galaxy{}
	if m := a.St.Next(a.Cat); m != nil {
		for i, c := range a.Cat.Courses {
			if c == m.Unit.Course {
				g.at = i
			}
		}
	}
	return g
}

// spot is where a galaxy lies on the map, as a share of its width and height.
func spot(cat *curriculum.Catalog, i int) (x, y float64) {
	mains, sides := 0, 0
	for _, c := range cat.Courses {
		if c.Main {
			mains++
		} else {
			sides++
		}
	}
	m, s := 0, 0
	for _, c := range cat.Courses[:i] {
		if c.Main {
			m++
		} else {
			s++
		}
	}
	if cat.Courses[i].Main {
		x = (float64(m) + 0.5) / float64(mains)
		return x, []float64{0.40, 0.24, 0.30, 0.42}[m%4]
	}
	return 0.40 + 0.25*float64(s), 0.80
}

func (s *galaxy) Name(*App) string { return "Star map" }
func (s *galaxy) Hints(*App) []Hint {
	return []Hint{{"arrows", "Choose"}, {"enter", "Fly there"}, {"f6", "Guide"}, {"esc", "Home"}}
}

func (s *galaxy) Enter(a *App) tea.Cmd { a.Lean.Rest(); return nil }

func (s *galaxy) Update(a *App, msg any) tea.Cmd {
	n := len(a.Cat.Courses)
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "esc", "backspace":
			return a.pop()
		case "enter":
			return s.open(a)
		case "f6":
			return a.push(newCodexCourse(a, a.Cat.Courses[s.at]))
		case "left", "right", "up", "down":
			s.steer(a, msg.Name)
		case "tab":
			s.at = (s.at + 1) % n
		case "home":
			s.at = 0
		case "end":
			s.at = n - 1
		}
	case Click:
		if kind, i := tui.ParseID(msg.ID); kind == "course" {
			if s.at == i {
				return s.open(a)
			}
			s.at = i
		}
	case Wheel:
		s.at = min(max(s.at+sign(msg.By), 0), n-1)
	}
	return nil
}

// steer picks the nearest galaxy in a direction.
func (s *galaxy) steer(a *App, dir string) {
	x0, y0 := spot(a.Cat, s.at)
	best, dist := -1, math.Inf(1)
	for i := range a.Cat.Courses {
		x, y := spot(a.Cat, i)
		dx, dy := x-x0, y-y0
		along, off := dx, dy
		switch dir {
		case "left":
			along = -dx
		case "up":
			along, off = -dy, dx
		case "down":
			along, off = dy, dx
		}
		limit := 0.05
		if dir == "up" || dir == "down" {
			limit = 0.25
		}
		if d := along + 1.5*math.Abs(off); i != s.at && along > limit && d < dist {
			best, dist = i, d
		}
	}
	if best >= 0 {
		s.at = best
	}
}

func (s *galaxy) open(a *App) tea.Cmd {
	c := a.Cat.Courses[s.at]
	if open, first := a.St.CourseOpen(a.Cat, c); !open {
		a.say(fmt.Sprintf("Out of range. %s comes first. You can switch the locks off in the settings.", a.galaxy(first).Name), art.Worried)
		return nil
	}
	return a.push(newSystem(a, c, nil))
}

func (s *galaxy) Draw(a *App, c *tui.Canvas) {
	th, t := a.th, a.scene()
	art.Sky(c, th, t, 11)
	info := 7
	sky := c.Sub(0, 0, c.W(), c.H()-info)
	gw := min(sky.W()/4-1, 34)
	small := sky.H() < 20
	gh := min(gw*2/5, sky.H()*2/5)
	at := func(i int) (int, int) {
		x, y := spot(a.Cat, i)
		return int(x * float64(sky.W())), int(y * float64(sky.H()-2))
	}

	for i, cr := range a.Cat.Courses {
		x, y := at(i)
		open, _ := a.St.CourseOpen(a.Cat, cr)
		w, h := gw, gh
		if !cr.Main {
			w, h = gw*2/3, max(gh*2/3, 3)
		}
		dim := 0.0
		if !open {
			dim = 0.72
		}
		g := a.galaxy(cr)
		art.Galaxy(sky.Sub(x-w/2, y-h/2, w, h), th.Palette(g.Palette), t, i, dim, th.Light())
	}

	// Routes join the rims of the galaxies.
	dots := art.NewDots(sky)
	line := func(i, j int, col tui.Color, moving bool) {
		x0, y0 := at(i)
		x1, y1 := at(j)
		fx0, fy0, fx1, fy1 := float64(2*x0), float64(4*y0), float64(2*x1), float64(4*y1)
		n := int(math.Hypot(fx1-fx0, fy1-fy0) / 3)
		for k := range n {
			f := 0.3 + 0.4*float64(k)/float64(n)
			bend := math.Sin(f*math.Pi) * -6
			c := col
			if moving {
				glow := 0.25 + math.Mod(t*0.12, 0.7) - f
				if glow > 0 && glow < 0.09 {
					c = th.Star
				}
			}
			dots.Set(int(fx0+(fx1-fx0)*f), int(fy0+(fy1-fy0)*f+bend), c)
		}
	}
	prev := -1
	for i, cr := range a.Cat.Courses {
		open, _ := a.St.CourseOpen(a.Cat, cr)
		if cr.Main {
			if prev >= 0 {
				col := th.Faint
				if open {
					col = th.Accent
				}
				line(prev, i, col, open)
			}
			prev = i
		} else {
			line(1, i, th.Faint, false) // side trips start at the second galaxy
		}
	}
	dots.Flush()

	for i, cr := range a.Cat.Courses {
		x, y := at(i)
		open, _ := a.St.CourseOpen(a.Cat, cr)
		w, h := gw, gh
		if !cr.Main {
			w, h = gw*2/3, max(gh*2/3, 3)
		}
		p := a.St.CourseProgress(cr)
		label := tui.FG(th.Dim)
		if i == s.at {
			label = tui.FG(th.Bright).With(tui.Bold)
			for _, k := range []struct {
				dx, dy int
				g      string
			}{{-w/2 - 1, -h / 2, "┏"}, {w/2 + 1, -h / 2, "┓"}, {-w/2 - 1, h/2 + 1, "┗"}, {w/2 + 1, h/2 + 1, "┛"}} {
				sky.Draw(x+k.dx, y+k.dy, k.g, tui.FG(th.Accent2).With(tui.Bold))
			}
		}
		names := tui.WrapText(cr.Title, sky.W()/4-1)
		if len(names) > 2 {
			short, _, _ := strings.Cut(cr.Title, ":")
			names = tui.WrapText(short, sky.W()/4-1)
		}
		if small && !cr.Main {
			names = []string{tui.Fit(cr.Title, sky.W()/4-1)}
		}
		ly := min(y+h/2+1, sky.H()-1-len(names))
		for _, name := range names {
			sky.Draw(min(max(x-tui.Width(name)/2, 1), sky.W()-tui.Width(name)-1), ly, name, label)
			ly++
		}
		ly--
		sub := fmt.Sprintf("%d%%", percent(p.Done, p.Total))
		subStyle := tui.FG(th.Accent)
		if !open {
			sub, subStyle = "locked", tui.FG(th.Faint)
		} else if p.Total > 0 && p.Done == p.Total {
			sub, subStyle = "charted ✓", tui.FG(th.Good)
		}
		if !cr.Main && !small {
			sub = "side trip · " + sub
		}
		sky.Mark(tui.ID("course", i), x-w/2, y-h/2, w, h+2)
		if small && !open { // the dark galaxy says it already
			continue
		}
		sky.Draw(min(max(x-tui.Width(sub)/2, 1), sky.W()-tui.Width(sub)-1), ly+1, sub, subStyle)
	}

	cr := a.Cat.Courses[s.at]
	g := a.galaxy(cr)
	box := a.panel(c.Sub(0, c.H()-info, c.W(), info), g.Name, true)
	box.PutFit(0, 0, box.W(), cr.Title, tui.FG(th.Bright).With(tui.Bold))
	if g.Tagline != "" {
		w := tui.Width(cr.Title)
		box.PutFit(w+3, 0, box.W()-w-3, g.Tagline, tui.FG(th.Dim).With(tui.Italic))
	}
	for i, l := range tui.WrapText(cr.Description, box.W()) {
		if i < 2 {
			box.PutFit(0, 1+i, box.W(), l, tui.FG(th.Text))
		}
	}
	p := a.St.CourseProgress(cr)
	a.progress(box, 0, 3, p.Done, p.Total, p.Stars, countAll(cr))
	if open, first := a.St.CourseOpen(a.Cat, cr); !open {
		box.PutFit(0, 4, box.W(), "Locked: explore "+a.galaxy(first).Name+" first, or switch the locks off in the settings.", tui.FG(th.Warn))
	} else if !cr.Main {
		box.PutFit(0, 4, box.W(), "A side trip: not needed for the endgame.", tui.FG(th.Dim))
	} else {
		box.PutFit(0, 4, box.W(), fmt.Sprintf("%d planets on the main route.", len(cr.Units)), tui.FG(th.Dim))
	}
}

func countAll(c *curriculum.Course) int {
	n := 0
	for _, u := range c.Units {
		n += len(u.Missions)
	}
	return n
}

func percent(done, total int) int {
	if total == 0 {
		return 0
	}
	return done * 100 / total
}

// progress draws a bar with missions done and stars collected.
func (a *App) progress(c *tui.Canvas, x, y, done, total, stars, missions int) {
	th := a.th
	w := min(max(c.W()-x-30, 8), 40)
	share := 0.0
	if total > 0 {
		share = float64(done) / float64(total)
	}
	c.Bar(x, y, w, share, th.Raised, th.Accent3, th.Accent, th.Good)
	at := c.Draw(x+w+1, y, fmt.Sprintf("%d/%d", done, total), tui.FG(th.Text))
	c.Draw(at+2, y, fmt.Sprintf("★ %d/%d", stars, 3*missions), tui.FG(th.Star))
}
