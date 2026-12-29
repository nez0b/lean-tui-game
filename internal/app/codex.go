package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// codex is the library: guides of all galaxies and planets with their pictures.
type codex struct {
	pages  []codexPage
	pick   list
	seen   list // scroll position of the contents
	read   bool // the page has the keys, not the contents
	slides slides
	text   pager
	wide   bool
}

type codexPage struct {
	course *curriculum.Course
	unit   *curriculum.Unit // nil for the introduction of a galaxy
}

func newCodex(a *App, u *curriculum.Unit) *codex {
	s := &codex{read: u != nil}
	if u == nil {
		if m := a.St.Next(a.Cat); m != nil {
			u = m.Unit
		}
	}
	for _, c := range a.Cat.Courses {
		s.pages = append(s.pages, codexPage{c, nil})
		for _, v := range c.Units {
			if v == u {
				s.pick.at = len(s.pages)
			}
			s.pages = append(s.pages, codexPage{c, v})
		}
	}
	s.load(a)
	return s
}

func newCodexCourse(a *App, c *curriculum.Course) *codex {
	s := newCodex(a, nil)
	for i, p := range s.pages {
		if p.course == c && p.unit == nil {
			s.pick.at = i
		}
	}
	s.read = true
	s.load(a)
	return s
}

func (s *codex) load(a *App) {
	s.text, s.slides = pager{}, slides{}
	if u := s.pages[s.pick.at].unit; u != nil {
		s.slides = a.slidesFor(u)
	}
}

func (s *codex) Name(*App) string { return "Codex" }
func (s *codex) Hints(*App) []Hint {
	if !s.read {
		return []Hint{{"up", "Choose page"}, {"enter", "Read"}, {"esc", "Back"}}
	}
	h := []Hint{{"up", "Scroll"}}
	if len(s.slides.ds) > 0 {
		h = append(h, Hint{"right", "Step the picture"})
	}
	return append(h, Hint{"n", "Next page"}, Hint{"tab", "Contents"}, Hint{"esc", "Back"})
}

func (s *codex) turn(a *App, by int) {
	at := s.pick.at
	s.pick.move(by, len(s.pages))
	if s.pick.at != at {
		s.load(a)
	}
}

func (s *codex) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "esc", "backspace", "f6":
			return a.pop()
		case "tab":
			s.read = !s.read
			return nil
		case "n":
			s.turn(a, 1)
			return nil
		case "p", "N":
			s.turn(a, -1)
			return nil
		}
		if !s.read {
			at := s.pick.at
			if s.pick.key(msg.Name, len(s.pages), 10) {
				if at != s.pick.at {
					s.load(a)
				}
			} else if msg.Name == "enter" || msg.Name == "right" {
				s.read = true
			}
			return nil
		}
		switch msg.Name {
		case "right", "enter":
			s.slides.step(a, 1)
		case "left":
			if !s.slides.step(a, -1) {
				s.read = false
			}
		default:
			s.text.key(msg.Name, 10)
		}
	case Click:
		switch kind, i := tui.ParseID(msg.ID); {
		case kind == "page" && !msg.Drag:
			s.read = !s.wide || i == s.pick.at
			if i != s.pick.at {
				s.pick.at = i
				s.load(a)
			}
		case msg.ID == "slide:0":
			s.slides.step(a, -1)
		case msg.ID == "slide:1", msg.ID == "picture" && !msg.Drag:
			s.slides.step(a, 1)
			s.read = true
		case msg.ID == "text":
			s.read = true
		}
	case Wheel:
		if kind, _ := tui.ParseID(msg.ID); kind == "page" || msg.ID == "contents" {
			s.turn(a, sign(msg.By))
		} else {
			s.text.top += msg.By
		}
	}
	return nil
}

func (s *codex) Draw(a *App, c *tui.Canvas) {
	s.wide = c.W() >= 108
	page := c
	if s.wide {
		s.drawContents(a, c.Sub(0, 0, 32, c.H()))
		page = c.Sub(32, 0, c.W()-32, c.H())
	} else if !s.read {
		s.drawContents(a, c)
		return
	}
	s.drawPage(a, page)
}

func (s *codex) drawContents(a *App, c *tui.Canvas) {
	th := a.th
	box := a.panel(c, "Contents", !s.read)
	box.Mark("contents", 0, 0, box.W(), box.H())
	s.seen.at = s.pick.at
	top := s.seen.view(len(s.pages), box.H())
	for y := 0; y < box.H() && top+y < len(s.pages); y++ {
		i := top + y
		p := s.pages[i]
		row := box.Sub(0, y, box.W()-1, 1)
		id := tui.ID("page", i)
		style, x, name := tui.FG(th.Accent3).With(tui.Bold), 0, p.course.Title
		if p.unit != nil {
			style, x, name = tui.FG(th.Text), 2, a.unitTitle(p.unit)
		}
		if i == s.pick.at {
			row.Fill(tui.Mix(th.Raised, th.Accent, 0.22))
			style = tui.FG(th.Bright).With(tui.Bold)
		} else if a.hover == id {
			row.Fill(th.Raised)
		}
		row.PutFit(x, 0, row.W()-x, name, style)
		row.Mark(id, 0, 0, row.W(), 1)
	}
	box.Scrollbar(box.W()-1, 0, box.H(), top, len(s.pages), tui.FG(th.Dim), tui.FG(th.Border))
}

func (s *codex) drawPage(a *App, c *tui.Canvas) {
	p := s.pages[s.pick.at]
	title, src := a.galaxy(p.course).Name, strings.TrimSpace(p.course.Welcome+"\n\n"+p.course.Guide)
	if p.unit != nil {
		title, src = a.unitTitle(p.unit), p.unit.Guide
		for _, m := range p.unit.Missions { // the lessons, to look things up again
			lesson := strings.TrimSpace(m.Lesson())
			if !strings.HasPrefix(lesson, "#") {
				lesson = "# " + m.Title + "\n\n" + lesson
			}
			src += "\n\n" + lesson
		}
	} else if src == "" {
		src = p.course.Description
	}
	if len(s.slides.ds) > 0 {
		_, h := s.slides.size()
		h += 2
		if src != "" && c.H()-h < 6 { // short window: picture first, text after the last frame
			h = min(h, c.H())
		}
		box := a.panel(c.Sub(0, 0, c.W(), min(h, c.H())), "Picture", false)
		box.Mark("picture", 0, 0, box.W(), box.H())
		s.slides.draw(a, box)
		c = c.Sub(0, h, c.W(), c.H()-h)
	}
	if c.H() < 4 {
		return
	}
	box := a.panel(c, title, s.read)
	box.Mark("text", 0, 0, box.W(), box.H())
	w := min(box.W()-3, 100)
	s.text.draw(a, box, a.markdown(src, w))
}
