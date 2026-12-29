package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/game"
	"leanvoyage/internal/tui"
)

// system is the map of one course: its units as planets along a path, and the
// missions of the chosen planet.
type system struct {
	course  *curriculum.Course
	at      int // planet
	mission list
	inside  bool // the mission list has the keys
	columns int
	scroll  int
	rested  float64 // when the choice last changed, to warm up Lean early
	warmed  string
}

func newSystem(a *App, c *curriculum.Course, m *curriculum.Mission) *system {
	s := &system{course: c, columns: 1, rested: a.t}
	if m == nil {
		// Start at the first planet with something left to do.
		for i, u := range c.Units {
			if p := a.St.UnitProgress(u); a.St.UnitOpen(a.Cat, u) && p.Done < p.Total {
				s.at = i
				break
			}
		}
		s.firstOpen(a)
	} else {
		s.at, s.inside = m.Unit.Index, true
		s.mission.at = m.Index
	}
	return s
}

func (s *system) unit() *curriculum.Unit { return s.course.Units[s.at] }

func (s *system) firstOpen(a *App) {
	s.mission = list{}
	for i, m := range s.unit().Missions {
		if r := a.St.Missions[m.Key()]; r == nil || r.Stars == 0 {
			s.mission.at = i
			return
		}
	}
}

func (s *system) Name(a *App) string { return a.galaxy(s.course).Name }
func (s *system) Hints(*App) []Hint {
	if s.inside {
		return []Hint{{"up", "Choose"}, {"enter", "Start mission"}, {"f6", "Guide"}, {"left", "Planets"}, {"esc", "Back"}}
	}
	return []Hint{{"arrows", "Choose planet"}, {"enter", "Land"}, {"f6", "Guide"}, {"esc", "Star map"}}
}

func (s *system) Enter(a *App) tea.Cmd {
	s.rested, s.warmed = a.t, ""
	lib := a.Lib.Stories[s.course.ID]
	return a.tellOnce("open:"+s.course.ID, a.galaxy(s.course).Name, lib.Opening)
}

func (s *system) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Tick:
		s.warm(a)
	case Key:
		s.rested = a.t
		if s.inside {
			return s.missionKey(a, msg.Name)
		}
		return s.planetKey(a, msg.Name)
	case Click:
		s.rested = a.t
		switch kind, i := tui.ParseID(msg.ID); kind {
		case "unit":
			if s.at == i {
				return s.land(a)
			}
			s.at, s.inside = i, false
			s.firstOpen(a)
		case "mission":
			was := s.mission.at == i && s.inside
			s.mission.at, s.inside = i, true
			if was || msg.Double {
				return s.start(a)
			}
		}
	case Wheel:
		s.rested = a.t
		if kind, _ := tui.ParseID(msg.ID); kind == "mission" || msg.ID == "missions" {
			s.mission.move(sign(msg.By), len(s.unit().Missions))
			s.inside = true
		} else {
			s.choose(a, s.at+sign(msg.By))
		}
	}
	return nil
}

// warm loads Mathlib while the player is still looking at the map.
func (s *system) warm(a *App) {
	if a.top() != Screen(s) || !s.course.Pack.Mathlib || a.t-s.rested < 0.6 || !a.St.UnitOpen(a.Cat, s.unit()) {
		return
	}
	m := s.unit().Missions[s.mission.at]
	if s.warmed != m.Key() {
		s.warmed = m.Key()
		if text, err := m.Read(); err == nil {
			a.Lean.Show(m.Unit.Course.Pack, m.Key(), text)
		}
	}
}

func (s *system) choose(a *App, i int) {
	if i = min(max(i, 0), len(s.course.Units)-1); i != s.at {
		s.at = i
		s.firstOpen(a)
	}
}

// first names what has to be explored before a locked planet opens: the galaxy
// before, or the planet before.
func (a *App) first(u *curriculum.Unit) (string, game.Progress) {
	if open, prev := a.St.CourseOpen(a.Cat, u.Course); !open {
		return a.galaxy(prev).Name, a.St.CourseProgress(prev)
	}
	prev := u.Course.Units[u.Index-1]
	return a.unitTitle(prev), a.St.UnitProgress(prev)
}

func (s *system) land(a *App) tea.Cmd {
	if !a.St.UnitOpen(a.Cat, s.unit()) {
		name, p := a.first(s.unit())
		a.say(fmt.Sprintf("%s is still out of range. Finish more of %s first (%d of %d done).", a.unitTitle(s.unit()), name, p.Done, p.Total), art.Worried)
		return nil
	}
	s.inside = true
	return nil
}

func (s *system) planetKey(a *App, name string) tea.Cmd {
	row, col := s.at/s.columns, s.at%s.columns
	if row%2 == 1 {
		col = s.columns - 1 - col // the path runs back and forth
	}
	put := func(row, col int) {
		if row < 0 {
			return
		}
		i := row*s.columns + col
		if row%2 == 1 {
			i = row*s.columns + s.columns - 1 - col
		}
		if row*s.columns < len(s.course.Units) {
			s.choose(a, i)
		}
	}
	switch name {
	case "left":
		if col > 0 {
			put(row, col-1)
		}
	case "right":
		if col < s.columns-1 {
			put(row, col+1)
		} else {
			return s.land(a)
		}
	case "up":
		put(row-1, col)
	case "down":
		put(row+1, col)
	case "tab":
		s.choose(a, s.at+1)
	case "home":
		s.choose(a, 0)
	case "end":
		s.choose(a, len(s.course.Units))
	case "enter":
		return s.land(a)
	case "f6":
		return a.push(newCodex(a, s.unit()))
	case "esc", "backspace":
		return a.back(newGalaxy(a))
	}
	return nil
}

func (s *system) missionKey(a *App, name string) tea.Cmd {
	if s.mission.key(name, len(s.unit().Missions), 8) {
		return nil
	}
	switch name {
	case "left", "esc", "backspace":
		s.inside = false
	case "enter", "right":
		return s.start(a)
	case "f6":
		return a.push(newCodex(a, s.unit()))
	case "tab":
		s.choose(a, s.at+1)
	}
	return nil
}

func (s *system) start(a *App) tea.Cmd {
	if !a.St.UnitOpen(a.Cat, s.unit()) {
		return s.land(a)
	}
	return a.push(newMission(a, s.unit().Missions[s.mission.at]))
}

// back returns to the page below if it is the kind wanted, or else opens it.
func (a *App) back(page Screen) tea.Cmd {
	if n := len(a.stack); n > 2 {
		return a.pop()
	}
	return a.swap(page)
}

func (s *system) Draw(a *App, c *tui.Canvas) {
	th, t := a.th, a.scene()
	art.Sky(c, th, t, 20+int(s.course.Title[0]))
	side := min(max(c.W()*2/5, 40), 64)
	s.drawPath(a, c.Sub(0, 0, c.W()-side, c.H()), t)
	s.drawUnit(a, c.Sub(c.W()-side, 0, side, c.H()), t)
}

// tile is the room for one planet: the planet, its name and its state.
type tile struct{ w, h int }

// fit picks the largest planets that let the whole galaxy show at once, and
// spreads them over the width.
func (s *system) fit(c *tui.Canvas) tile {
	w := c.W() - 2
	for _, t := range []tile{{30, 11}, {22, 9}, {18, 7}} {
		cols := max(w/t.w, 1)
		if t.h == 7 || cols > 1 && (len(s.course.Units)+cols-1)/cols*t.h <= c.H() {
			return tile{min(w/cols, 32), t.h}
		}
	}
	return tile{}
}

// planetName shortens a name that is too long to stand under its planet.
func planetName(name string, w int) string {
	if tui.Width(name) > w {
		name = strings.TrimSuffix(name, " World")
	}
	return tui.Fit(name, w)
}

func (s *system) drawPath(a *App, c *tui.Canvas, t float64) {
	th := a.th
	size := s.fit(c)
	tileW, tileH := size.w, size.h
	ph := tileH - 2 // rows of the planet itself
	s.columns = max((c.W()-2)/tileW, 1)
	rows := (len(s.course.Units) + s.columns - 1) / s.columns
	visible := max(c.H()/tileH, 1)
	row := s.at / s.columns
	s.scroll = min(max(s.scroll, row-visible+1), row)
	s.scroll = min(max(s.scroll, 0), max(rows-visible, 0))
	left := (c.W() - s.columns*tileW) / 2
	place := func(i int) (x, y int) {
		r, k := i/s.columns, i%s.columns
		if r%2 == 1 {
			k = s.columns - 1 - k
		}
		return left + k*tileW, (r-s.scroll)*tileH + (c.H()-visible*tileH)/2
	}
	for i, u := range s.course.Units { // the path
		if i == 0 {
			continue
		}
		x0, y0 := place(i - 1)
		x1, y1 := place(i)
		open := a.St.UnitOpen(a.Cat, u)
		st := tui.FG(th.Faint)
		if open {
			st = tui.FG(th.Accent)
		}
		mid := tileW / 2
		if y0 == y1 {
			for x := min(x0, x1) + mid + ph; x < max(x0, x1)+mid-ph+1; x++ {
				phase := x - x0 - mid
				if x1 < x0 {
					phase = -phase
				}
				g := "·"
				if open && (phase-int(t*6))%9 == 0 {
					g = "•"
				}
				c.Draw(x, y0+ph/2, g, st)
			}
		} else {
			for y := y0 + ph; y < y1; y++ {
				c.Draw(x0+mid+ph+1, y, "·", st)
			}
			c.Draw(x0+mid+ph+1, y0+ph-1, "·", st)
			c.Draw(x0+mid+ph+1, y1, "·", st)
		}
	}
	for i, u := range s.course.Units {
		x, y := place(i)
		if y < -tileH || y >= c.H() || i/s.columns < s.scroll || i/s.columns >= s.scroll+visible {
			continue
		}
		tile := c.Sub(x, y, tileW, tileH)
		open := a.St.UnitOpen(a.Cat, u)
		p := a.St.UnitProgress(u)
		dim := 0.0
		if !open {
			dim = 0.7
		}
		story := a.unitStory(u)
		px := art.NewPixels(tile.Sub(0, 0, tileW, ph))
		art.Planet(px, float64(tileW)/2, float64(ph)-0.5, float64(ph)-1.1, story.Biome, t, i+1, dim, th.BG)
		px.Flush()
		name := planetName(a.unitTitle(u), tileW-2)
		style := tui.FG(th.Dim)
		if open {
			style = tui.FG(th.Text)
		}
		if i == s.at {
			style = tui.FG(th.Bright).With(tui.Bold)
			k := tui.FG(th.Accent2).With(tui.Bold)
			tile.Draw(1, 0, "┏", k)
			tile.Draw(tileW-2, 0, "┓", k)
			tile.Draw(1, ph-1, "┗", k)
			tile.Draw(tileW-2, ph-1, "┛", k)
		}
		nx := (tileW - tui.Width(name)) / 2
		tile.Sub(nx-1, ph, tui.Width(name)+2, 1).Fill(th.BG)
		tile.Draw(nx, ph, name, style)
		s.badge(a, tile, p, open, len(u.Missions))
		tile.Mark(tui.ID("unit", i), 0, 0, tileW, tileH)
	}
	c.Scrollbar(c.W()-1, 0, c.H(), s.scroll*tileH, rows*tileH, tui.FG(th.Dim), tui.FG(th.Border))
}

// badge shows a unit's missions as small moons, or its state in words.
func (s *system) badge(a *App, tile *tui.Canvas, p game.Progress, open bool, n int) {
	th := a.th
	var l tui.Line
	switch {
	case !open:
		l = tui.Line{{Text: "locked", Style: tui.FG(th.Faint)}}
	case p.Total > 0 && p.Done == p.Total && p.Stars == 3*n:
		l = tui.Line{{Text: "★ perfect", Style: tui.FG(th.Star)}}
	case p.Total > 0 && p.Done == p.Total:
		l = tui.Line{{Text: "✓ clear", Style: tui.FG(th.Good)}}
	case n <= 12:
		for i := range p.Total {
			g, st := "○", tui.FG(th.Faint)
			if i < p.Done {
				g, st = "●", tui.FG(th.Star)
			}
			l = append(l, tui.Span{Text: g, Style: st})
		}
	default:
		l = tui.Line{{Text: fmt.Sprintf("%d of %d", p.Done, p.Total), Style: tui.FG(th.Star)}}
	}
	x := (tile.W() - l.Width()) / 2
	tile.Sub(x-1, tile.H()-1, l.Width()+2, 1).Fill(th.BG)
	tile.PutLine(x, tile.H()-1, l)
}

func (s *system) drawUnit(a *App, c *tui.Canvas, t float64) {
	th := a.th
	u := s.unit()
	story := a.unitStory(u)
	open := a.St.UnitOpen(a.Cat, u)
	p := a.St.UnitProgress(u)
	box := a.panel(c, "Planet "+story.Planet, s.inside)
	y := 0
	if c.H() >= 36 {
		dim := 0.0
		if !open {
			dim = 0.6
		}
		px := art.NewPixels(box.Sub(0, 0, box.W(), 11))
		art.Planet(px, float64(box.W())/2, 10.5, 9, story.Biome, t, s.at+1, dim, th.Panel)
		px.Flush()
		y = 11
	}
	box.PutFit(0, y, box.W(), a.unitTitle(u), tui.FG(th.Bright).With(tui.Bold))
	a.progress(box, 0, y+1, p.Done, p.Total, p.Stars, len(u.Missions))
	y += 3
	if !open {
		name, q := a.first(u)
		for i, l := range tui.WrapText(fmt.Sprintf("Locked. Most of %s comes first: %d of %d missions done.", name, q.Done, q.Total), box.W()) {
			box.Draw(0, y+i, l, tui.FG(th.Warn))
		}
		y += 3
	}
	h := box.H() - y
	box.Mark("missions", 0, y, box.W(), h)
	top := s.mission.view(len(u.Missions), h)
	for i := top; i < min(top+h, len(u.Missions)); i++ {
		m := u.Missions[i]
		yy := y + i - top
		id := tui.ID("mission", i)
		stars := 0
		if r := a.St.Missions[m.Key()]; r != nil {
			stars = r.Stars
		}
		row := box.Sub(0, yy, box.W()-1, 1)
		style := tui.FG(th.Text)
		if i == s.mission.at && s.inside {
			row.Tint(tui.Mix(th.Raised, th.Accent, 0.22))
			style = tui.FG(th.Bright).With(tui.Bold)
		} else if a.hover == id {
			row.Tint(th.Raised)
		}
		if !open {
			style = tui.FG(th.Faint)
		}
		mark, tone := "○", th.Faint
		switch {
		case stars > 0 && m.Boss:
			mark, tone = "◆", th.Good
		case stars > 0:
			mark, tone = "●", th.Good
		case m.Boss:
			mark, tone = "◆", th.Bad
		case m.Ungraded:
			mark, tone = "◌", th.Dim
		}
		row.Draw(1, 0, mark, tui.FG(tone))
		note := ""
		switch {
		case m.Ungraded:
			note = "open problem"
		case m.Optional:
			note = "optional"
		case m.Boss && stars == 0:
			note = "boss"
		}
		right := 4
		if note != "" {
			right = tui.Width(note) + 1
			if stars == 0 {
				row.PutRight(1, 0, note, tui.FG(th.Dim).With(tui.Italic))
			}
		}
		if stars > 0 {
			row.Stars(row.W()-4, 0, stars, tui.FG(th.Star), tui.FG(th.Faint))
			right = 4
		}
		row.PutFit(3, 0, row.W()-right-4, m.Title, style)
		box.Mark(id, 0, yy, box.W()-1, 1)
	}
	box.Scrollbar(box.W()-1, y, h, top, len(u.Missions), tui.FG(th.Dim), tui.FG(th.Border))
}
