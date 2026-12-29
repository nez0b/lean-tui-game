package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/art"
	"leanvoyage/internal/tui"
)

// cards is the collection of tactic cards.
type cards struct {
	stepper
	order   []int // cards in family order
	pick    list
	proof   bool // the arrows step through the proof
	about   pager
	scrolls list
}

// newCards opens the collection, at the card for a tactic if there is one.
func newCards(a *App, word string) *cards {
	s := &cards{}
	seen := map[string]bool{}
	for _, c := range a.Lib.Cards { // families in the order they first appear
		if seen[c.Family] {
			continue
		}
		seen[c.Family] = true
		for i, d := range a.Lib.Cards {
			if d.Family == c.Family {
				s.order = append(s.order, i)
			}
		}
	}
	for i, n := range s.order {
		if c := a.Lib.Cards[n]; word != "" && (c.ID == word || c.Name == word || strings.Fields(c.Name)[0] == word) {
			s.pick.at = i
			break
		}
	}
	s.load(a)
	return s
}

func (s *cards) card(a *App) *content.Card {
	if len(s.order) == 0 {
		return nil
	}
	return &a.Lib.Cards[s.order[s.pick.at]]
}

func (s *cards) load(a *App) {
	if c := s.card(a); c != nil {
		s.stepper = newStepper(c.Source, c.Steps, a.t)
	}
	s.about = pager{}
}

func (s *cards) Name(*App) string { return "Tactic cards" }
func (s *cards) Hints(*App) []Hint {
	if s.proof {
		return []Hint{{"right", "Step"}, {"p", "Play or pause"}, {"tab", "Card list"}, {"esc", "Back to the list"}}
	}
	return []Hint{{"up", "Choose card"}, {"enter", "Play the example"}, {"esc", "Back"}}
}

func (s *cards) study(a *App) {
	c := s.card(a)
	if c == nil || !s.last() || a.St.Cards[c.ID] {
		return
	}
	for _, x := range a.St.StudyCard(a.Cat, c.ID, a.Now()) {
		a.say("Badge: "+x.Name+". "+x.How+".", art.Happy)
	}
	a.keep()
}

func (s *cards) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Tick:
		if s.auto {
			s.tick(a)
			s.study(a)
		}
	case Key:
		if s.proof {
			s.auto = s.auto && msg.Name == "p"
			switch msg.Name {
			case "right", "down", "enter":
				if !s.step(a, 1) && msg.Name == "enter" {
					s.proof = false
				}
				s.study(a)
			case "left", "up":
				s.step(a, -1)
			case "home":
				s.at, s.since = 0, a.t
			case "p":
				s.auto = !s.auto
				if s.auto && s.last() {
					s.at = 0
				}
				s.since = a.t
			case "esc", "tab", "backspace":
				s.proof = false
			}
			return nil
		}
		if s.pick.key(msg.Name, len(s.order), 10) {
			s.load(a)
			return nil
		}
		switch msg.Name {
		case "enter", "right", "tab":
			s.proof = len(s.steps) > 0
			s.at, s.since = 0, a.t
			s.study(a)
		case "esc", "backspace", "f2":
			return a.pop()
		}
	case Click:
		switch kind, i := tui.ParseID(msg.ID); kind {
		case "card":
			if s.pick.at != i {
				s.pick.at, s.proof = i, false
				s.load(a)
			} else if !msg.Drag {
				s.proof = len(s.steps) > 0
			}
		case "related":
			c := s.card(a)
			for k, n := range s.order {
				if a.Lib.Cards[n].ID == c.Related[i] {
					s.pick.at, s.proof = k, false
					s.load(a)
					break
				}
			}
		case "proof":
			if !msg.Drag {
				s.proof = true
				s.step(a, 1)
				s.study(a)
			}
		}
	case Wheel:
		if kind, _ := tui.ParseID(msg.ID); kind == "card" || msg.ID == "cards" {
			s.pick.move(sign(msg.By), len(s.order))
			s.load(a)
		} else if msg.ID == "about" {
			s.about.top += msg.By
		} else {
			s.step(a, sign(msg.By))
			s.study(a)
		}
	}
	return nil
}

func (s *cards) Draw(a *App, c *tui.Canvas) {
	card := s.card(a)
	if card == nil {
		c.PutCenter(c.H()/2, "No cards yet.", tui.FG(a.th.Dim))
		return
	}
	lw := 22
	if c.W() >= 110 {
		lw = 26
	}
	s.drawList(a, c.Sub(0, 0, lw, c.H()))
	c = c.Sub(lw, 0, c.W()-lw, c.H())
	top := min(max(len(card.Shape)+5, c.H()*2/5), 15)
	if c.H() < 28 { // room for one half only
		if s.proof {
			s.drawProof(a, c)
		} else {
			s.drawAbout(a, c, card)
		}
		return
	}
	s.drawAbout(a, c.Sub(0, 0, c.W(), top), card)
	s.drawProof(a, c.Sub(0, top, c.W(), c.H()-top))
}

func (s *cards) drawProof(a *App, c *tui.Canvas) {
	c.Mark("proof:0", 0, 0, c.W(), c.H())
	if len(s.steps) == 0 {
		s.drawCode(a, a.panel(c, "Example", s.proof))
		return
	}
	s.stepper.draw(a, c)
	if !s.proof {
		c.Fade(a.th.BG, 0.25)
	}
}

func (s *cards) drawList(a *App, c *tui.Canvas) {
	th := a.th
	box := a.panel(c, "Cards", !s.proof)
	box.Mark("cards", 0, 0, box.W(), box.H())
	type row struct {
		card   int
		family string
	}
	var rows []row
	at, last := 0, ""
	for i, n := range s.order {
		if f := a.Lib.Cards[n].Family; f != last {
			rows = append(rows, row{-1, f})
			last = f
		}
		if i == s.pick.at {
			at = len(rows)
		}
		rows = append(rows, row{i, ""})
	}
	s.scrolls.at = at
	top := s.scrolls.view(len(rows), box.H())
	if at == 1 {
		top = 0
	}
	for y := 0; y < box.H() && top+y < len(rows); y++ {
		r := rows[top+y]
		if r.card < 0 {
			box.PutFit(0, y, box.W(), r.family, tui.FG(th.Accent3).With(tui.Bold))
			continue
		}
		card := a.Lib.Cards[s.order[r.card]]
		line := box.Sub(0, y, box.W()-1, 1)
		style := tui.FG(th.Text)
		id := tui.ID("card", r.card)
		if r.card == s.pick.at {
			line.Fill(tui.Mix(th.Raised, th.Accent, 0.22))
			style = tui.FG(th.Bright).With(tui.Bold)
		} else if a.hover == id {
			line.Fill(th.Raised)
		}
		mark, tone := "○", th.Faint
		if a.St.Cards[card.ID] {
			mark, tone = "●", th.Good
		}
		line.Draw(1, 0, mark, tui.FG(tone))
		line.PutFit(3, 0, line.W()-3, card.Name, style)
		line.Mark(id, 0, 0, line.W(), 1)
	}
	box.Scrollbar(box.W()-1, 0, box.H(), top, len(rows), tui.FG(th.Dim), tui.FG(th.Border))
}

func (s *cards) drawAbout(a *App, c *tui.Canvas, card *content.Card) {
	th := a.th
	box := a.panel(c, card.Name, false)
	sw := widest(card.Shape) + 2
	tw := box.W()
	if tw >= sw+36 {
		tw -= sw + 3
		pic := box.Sub(tw+2, 0, sw, box.H())
		for y, l := range card.Shape {
			a.shapeLine(pic, y+max((box.H()-len(card.Shape))/2, 0), l)
		}
	}
	var lines []tui.Line
	lines = append(lines, tui.Line(a.inline(card.Tagline, tui.FG(th.Bright).With(tui.Bold))).Wrap(tw-2, 0)...)
	lines = append(lines, nil)
	lines = append(lines, a.markdown(card.Use, tw-2)...)
	if tw == box.W() { // the picture did not fit beside the text
		lines = append(lines, nil)
		for _, l := range card.Shape {
			lines = append(lines, tui.Line{{Text: l, Style: tui.FG(th.Accent)}})
		}
	}
	lines = append(lines, nil)
	for _, p := range card.Pitfalls {
		l := append(tui.Line{{Text: "▲ ", Style: tui.FG(th.Warn)}}, a.inline(p, tui.FG(th.Text))...)
		lines = append(lines, l.Wrap(tw-2, 2)...)
	}
	text := box.Sub(0, 0, tw, box.H()-1)
	text.Mark("about", 0, 0, tw, box.H()-1)
	s.about.draw(a, text, lines)
	x := box.Draw(0, box.H()-1, "See also ", tui.FG(th.Dim))
	for i, r := range card.Related {
		name := r
		for _, d := range a.Lib.Cards {
			if d.ID == r {
				name = d.Name
			}
		}
		id := tui.ID("related", i)
		st := tui.FG(th.Accent)
		if a.hover == id {
			st = st.With(tui.Underline)
		}
		if x+tui.Width(name) > box.W() {
			break
		}
		box.Mark(id, x, box.H()-1, tui.Width(name), 1)
		x = box.Draw(x, box.H()-1, name, st) + 2
	}
}

// shapeLine colours one line of a before and after picture.
func (a *App) shapeLine(c *tui.Canvas, y int, l string) {
	th := a.th
	style := tui.FG(th.Text)
	t := strings.TrimSpace(l)
	switch {
	case strings.HasPrefix(t, "⊢"):
		style = tui.FG(th.Goal).With(tui.Bold)
	case strings.ContainsAny(t, "│▼▲") || strings.HasPrefix(t, "├") || strings.HasPrefix(t, "└") || strings.HasPrefix(t, "┌"):
		style = tui.FG(th.Accent2)
	}
	c.Draw(0, y, l, style)
}
