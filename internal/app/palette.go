package app

import (
	"sort"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// palette finds any page, mission, guide or card by typing part of its name.
type palette struct {
	list
	query string
	all   []entry
	found []entry
}

type entry struct {
	label, kind string
	open        func(a *App) tea.Cmd
}

func newPalette(a *App) *palette {
	s := &palette{}
	page := func(name string, open func(a *App) Screen) {
		s.all = append(s.all, entry{name, "page", func(a *App) tea.Cmd { return a.home(open(a)) }})
	}
	if m := a.St.Next(a.Cat); m != nil {
		s.all = append(s.all, entry{"Next mission: " + m.Title, "mission", func(a *App) tea.Cmd { return a.goTo(m) }})
	}
	if t, ok := a.top().(*mission); ok { // what can be done here comes first
		for _, h := range t.Hints(a) {
			key := h.Key
			s.all = append(s.all, entry{h.Label, "here · " + a.keyLabel(key), func(a *App) tea.Cmd { return t.Update(a, Key{Name: key}) }})
		}
		s.all = append(s.all, entry{"Show or hide the whole file", "here · ^L", func(a *App) tea.Cmd { return t.Update(a, Key{Name: "ctrl+l"}) }})
	}
	page("Star map", func(a *App) Screen { return newGalaxy(a) })
	page("Codex", func(a *App) Screen { return newCodex(a, nil) })
	page("Tactic cards", func(a *App) Screen { return newCards(a, "") })
	page("Blueprints", func(a *App) Screen { return newBlueprint(a, nil) })
	page("Lab", func(a *App) Screen { return newLab(a) })
	page("Logbook", func(a *App) Screen { return &logbook{} })
	page("Settings", func(a *App) Screen { return &settings{} })
	s.all = append(s.all, entry{"Home", "page", func(a *App) tea.Cmd { return a.home() }},
		entry{"Help", "page", func(a *App) tea.Cmd { return a.push(&help{}) }},
		entry{"Quit", "action", func(a *App) tea.Cmd { return a.quit() }})
	for _, c := range a.Cat.Courses {
		s.all = append(s.all, entry{a.galaxy(c).Name + ": " + c.Title, "galaxy", func(a *App) tea.Cmd { return a.home(newGalaxy(a), newSystem(a, c, nil)) }})
	}
	for _, c := range a.Lib.Cards {
		s.all = append(s.all, entry{c.Name, "card", func(a *App) tea.Cmd { return a.push(newCards(a, c.ID)) }})
	}
	for _, c := range a.Cat.Courses {
		for _, u := range c.Units {
			s.all = append(s.all, entry{a.unitTitle(u), "guide", func(a *App) tea.Cmd { return a.push(newCodex(a, u)) }})
			for _, m := range u.Missions {
				label := m.Title
				if !strings.Contains(label, m.Name) {
					label += "  " + m.Name
				}
				s.all = append(s.all, entry{label, a.unitTitle(u), func(a *App) tea.Cmd { return a.goTo(m) }})
			}
		}
	}
	s.search()
	return s
}

// goTo opens a mission with its map below it.
func (a *App) goTo(m *curriculum.Mission) tea.Cmd {
	if !a.St.UnitOpen(a.Cat, m.Unit) {
		a.say(m.Title+" is on a planet that is still locked. The settings can switch the locks off.", art.Worried)
		return a.home(newGalaxy(a), newSystem(a, m.Unit.Course, m))
	}
	return a.home(newGalaxy(a), newSystem(a, m.Unit.Course, m), newMission(a, m))
}

// score rates how well a name fits what was typed; negative means not at all.
func score(query, name string) int {
	q, n := []rune(strings.ToLower(query)), []rune(strings.ToLower(name))
	if i := strings.Index(string(n), string(q)); i >= 0 {
		s := 1000 - len(n)
		if i == 0 {
			s += 500
		} else if r := []rune(string(n)[:i]); !unicode.IsLetter(r[len(r)-1]) {
			s += 250
		}
		return s
	}
	// Letters in order, with a cost for every gap.
	i, last, cost := 0, -1, 0
	for j, r := range n {
		if i < len(q) && r == q[i] {
			if last >= 0 && j > last+1 && unicode.IsLetter(n[j-1]) {
				cost += 20 // not at the start of a word
			}
			last = j
			i++
		}
	}
	if i < len(q) || cost > 20*len(q)/3 {
		return -1
	}
	return 400 - cost - len(n)
}

func (s *palette) search() {
	s.list = list{}
	if s.query == "" {
		s.found = s.all
		return
	}
	type hit struct {
		e entry
		s int
	}
	var hits []hit
	for _, e := range s.all {
		if v := max(score(s.query, e.label), score(s.query, e.kind+" "+e.label)-300); v >= 0 {
			hits = append(hits, hit{e, v})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return hits[i].s > hits[j].s })
	s.found = nil
	for _, h := range hits {
		s.found = append(s.found, h.e)
	}
}

func (s *palette) Name(*App) string { return "Go to" }
func (s *palette) Typing() bool     { return true }
func (s *palette) Hints(*App) []Hint {
	return []Hint{{"up", "Choose"}, {"enter", "Open"}, {"esc", "Close"}}
}
func (s *palette) Size(a *App) (int, int) { return 74, min(a.h-4, 24) }

func (s *palette) Update(a *App, msg any) tea.Cmd {
	choose := func(i int) tea.Cmd {
		if i >= len(s.found) {
			return nil
		}
		a.drop()
		return s.found[i].open(a)
	}
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "esc", "ctrl+c", "ctrl+p":
			return a.pop()
		case "enter":
			return choose(s.at)
		case "backspace":
			if r := []rune(s.query); len(r) > 0 {
				s.query = string(r[:len(r)-1])
				s.search()
			}
		case "ctrl+u":
			s.query = ""
			s.search()
		case "ctrl+n", "tab":
			s.move(1, len(s.found))
		case "shift+tab":
			s.move(-1, len(s.found))
		case "home", "end":
		default:
			if s.key(msg.Name, len(s.found), 10) {
				return nil
			}
			if msg.Text != "" {
				s.query += msg.Text
				s.search()
			}
		}
	case Paste:
		s.query += strings.TrimSpace(strings.ReplaceAll(msg.Text, "\n", " "))
		s.search()
	case Click:
		if kind, i := tui.ParseID(msg.ID); kind == "entry" && !msg.Drag {
			return choose(i)
		}
	case Wheel:
		s.move(msg.By, len(s.found))
	}
	return nil
}

func (s *palette) Draw(a *App, c *tui.Canvas) {
	th := a.th
	box := a.panel(c, "Go to", true)
	x := box.Draw(1, 0, "▶ ", tui.FG(th.Accent2))
	if s.query == "" {
		box.Draw(x, 0, "type part of a name", tui.FG(th.Faint))
	}
	shown := s.query
	for tui.Width(shown) > box.W()-6 {
		shown = string([]rune(shown)[1:])
	}
	a.showCursor(box, box.Draw(x, 0, shown, tui.FG(th.Bright)), 0)
	box.Draw(0, 1, strings.Repeat("─", box.W()), tui.FG(th.Border))
	h := box.H() - 2
	top := s.view(len(s.found), h)
	for i := top; i < min(top+h, len(s.found)); i++ {
		e := s.found[i]
		id := tui.ID("entry", i)
		row := box.Sub(0, 2+i-top, box.W()-1, 1)
		style := tui.FG(th.Text)
		if i == s.at {
			row.Fill(tui.Mix(th.Raised, th.Accent, 0.22))
			style = tui.FG(th.Bright).With(tui.Bold)
		} else if a.hover == id {
			row.Fill(th.Raised)
		}
		kind := tui.Fit(e.kind, 24)
		row.PutRight(1, 0, kind, tui.FG(th.Dim))
		row.PutFit(1, 0, row.W()-tui.Width(kind)-4, e.label, style)
		row.Mark(id, 0, 0, row.W(), 1)
	}
	if len(s.found) == 0 {
		box.Draw(1, 3, "Nothing by that name.", tui.FG(th.Dim))
	}
	box.Scrollbar(box.W()-1, 2, h, top, len(s.found), tui.FG(th.Dim), tui.FG(th.Border))
}
