package app

import (
	"fmt"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// slides steps through the concept diagrams of a unit.
type slides struct {
	ds        []content.Diagram
	at, frame int
	since     float64
	old       []string // the picture before, to show what changed
}

func (a *App) slidesFor(u *curriculum.Unit) slides {
	return slides{ds: a.Lib.DiagramsFor(u.Course.ID, u.ID)}
}

func (s *slides) size() (w, h int) {
	w = 60
	for _, d := range s.ds {
		for _, f := range d.Frames {
			w = max(w, widest(f.Lines))
			h = max(h, len(f.Lines)+len(tui.WrapText(f.Caption, 68)))
		}
	}
	return w, h + 3
}

// step moves by one frame and on to the next picture. It reports whether there
// was one.
func (s *slides) step(a *App, by int) bool {
	if len(s.ds) == 0 {
		return false
	}
	at, frame := s.at, s.frame+by
	if frame >= len(s.ds[at].Frames) {
		at, frame = at+1, 0
	} else if frame < 0 {
		at--
		if at >= 0 {
			frame = len(s.ds[at].Frames) - 1
		}
	}
	if at < 0 || at >= len(s.ds) {
		return false
	}
	s.old = nil
	if at == s.at {
		s.old = s.ds[at].Frames[s.frame].Lines
	}
	s.at, s.frame, s.since = at, frame, a.t
	return true
}

// draw paints the current frame: caption, picture and position.
func (s *slides) draw(a *App, c *tui.Canvas) {
	th := a.th
	d := s.ds[s.at]
	f := d.Frames[s.frame]
	c.PutFit(0, 0, c.W()-1, d.Title, tui.FG(th.Accent2).With(tui.Bold))
	y := 1
	for _, l := range tui.Line(a.inline(f.Caption, tui.FG(th.Text))).Wrap(c.W()-1, 0) {
		c.PutLine(0, y, l)
		y++
	}
	y++
	w := 0
	for _, g := range d.Frames { // keep the picture still while stepping
		w = max(w, widest(g.Lines))
	}
	pic := c.Sub(max((c.W()-w)/2, 0), y, w, c.H()-y-1)
	a.drawDiagram(pic, &d, s.frame)
	if age := a.t - s.since; s.old != nil && age < 1.2 && !a.St.Settings.ReducedMotion {
		glow := tui.Mix(tui.Mix(th.Panel, th.Accent, 0.35), th.Panel, age/1.2)
		for i, line := range f.Lines {
			was := ""
			if i < len(s.old) {
				was = s.old[i]
			}
			if was == line {
				continue
			}
			o, n := []rune(was), []rune(line)
			from, to := 0, len(n) // the changed middle of the line
			for from < len(o) && from < to && o[from] == n[from] {
				from++
			}
			for k := 1; k <= len(o)-from && k <= len(n)-from && o[len(o)-k] == n[len(n)-k]; k++ {
				to = len(n) - k
			}
			pic.Sub(from, i, to-from, 1).Tint(glow)
		}
	}
	// One mark per frame, grouped by picture.
	var dots tui.Line
	total, now := 0, 0
	for i, g := range s.ds {
		if i > 0 {
			dots = append(dots, tui.Span{Text: "  ", Style: tui.FG(th.Dim)})
		}
		for k := range g.Frames {
			m, st := "○ ", tui.FG(th.Faint)
			if i == s.at && k == s.frame {
				m, st = "● ", tui.FG(th.Accent)
				now = total
			}
			total++
			dots = append(dots, tui.Span{Text: m, Style: st})
		}
	}
	if dots.Width() > c.W()-4 {
		dots = tui.Line{{Text: fmt.Sprintf("%d of %d", now+1, total), Style: tui.FG(th.Dim)}}
	}
	x := (c.W() - dots.Width()) / 2
	c.Draw(x-3, c.H()-1, "◀", tui.FG(th.Dim))
	c.Mark("slide:0", x-4, c.H()-1, 3, 1)
	c.PutLine(x, c.H()-1, dots)
	c.Draw(x+dots.Width()+2, c.H()-1, "▶", tui.FG(th.Dim))
	c.Mark("slide:1", x+dots.Width()+1, c.H()-1, 3, 1)
}

// pictures shows the diagrams of a planet over the mission.
type pictures struct{ slides }

func newPictures(a *App, u *curriculum.Unit) *pictures { return &pictures{a.slidesFor(u)} }

func (s *pictures) Name(*App) string  { return "Pictures" }
func (s *pictures) Hints(*App) []Hint { return []Hint{{"left", "Step"}, {"esc", "Close"}} }
func (s *pictures) Size(a *App) (int, int) {
	w, h := s.size()
	return max(w, 68) + 6, h + 3
}

func (s *pictures) Enter(a *App) tea.Cmd {
	if len(s.ds) == 0 {
		return a.pop()
	}
	return nil
}

func (s *pictures) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "right", "enter", "down":
			if !s.step(a, 1) && msg.Name == "enter" {
				return a.pop()
			}
		case "left", "up":
			s.step(a, -1)
		case "esc", "f7":
			return a.pop()
		}
	case Click:
		if msg.ID == "slide:0" {
			s.step(a, -1)
		} else if msg.ID == "slide:1" {
			s.step(a, 1)
		}
	case Wheel:
		s.step(a, sign(msg.By))
	}
	return nil
}

func (s *pictures) Draw(a *App, c *tui.Canvas) {
	box := a.panel(c, "Pictures", true)
	if len(s.ds) > 0 {
		s.draw(a, box.Sub(1, 0, box.W()-2, box.H()))
	}
}
