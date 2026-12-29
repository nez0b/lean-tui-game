package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/tui"
)

type title struct{ list }

type menuItem struct {
	id, label, about string
	open             func(a *App) tea.Cmd
}

func (s *title) items(a *App) []menuItem {
	m := a.St.Next(a.Cat)
	first := len(a.St.Missions) == 0
	label, about := "Continue", ""
	if first {
		label = "Begin the voyage"
	}
	if m != nil {
		about = a.galaxy(m.Unit.Course).Name + " › " + a.unitTitle(m.Unit) + " › " + m.Title
	}
	items := []menuItem{}
	if m != nil {
		items = append(items, menuItem{"continue", label, about, func(a *App) tea.Cmd { return a.goTo(m) }})
	}
	return append(items,
		menuItem{"map", "Star map", "Every galaxy, planet and mission", func(a *App) tea.Cmd { return a.push(newGalaxy(a)) }},
		menuItem{"codex", "Codex", "Guides and moving diagrams, planet by planet", func(a *App) tea.Cmd { return a.push(newCodex(a, nil)) }},
		menuItem{"cards", "Tactic cards", "What each tactic does to a goal, step by step", func(a *App) tea.Cmd { return a.push(newCards(a, "")) }},
		menuItem{"blueprint", "Blueprints", "How the big theorems are built from lemmas", func(a *App) tea.Cmd { return a.push(newBlueprint(a, nil)) }},
		menuItem{"lab", "Lab", "A blank page with live goals, for your own theorems", func(a *App) tea.Cmd { return a.push(newLab(a)) }},
		menuItem{"logbook", "Logbook", "Stars, streak and badges", func(a *App) tea.Cmd { return a.push(&logbook{}) }},
		menuItem{"settings", "Settings", "Locks, themes, motion", func(a *App) tea.Cmd { return a.push(&settings{}) }},
		menuItem{"quit", "Quit", "Your progress is saved", func(a *App) tea.Cmd { return a.quit() }},
	)
}

func (s *title) Name(*App) string { return "Home" }
func (s *title) Bare() bool       { return true }
func (s *title) Hints(*App) []Hint {
	return []Hint{{"up", "Choose"}, {"enter", "Open"}, {"ctrl+q", "Quit"}}
}

func (s *title) Enter(a *App) tea.Cmd { a.Lean.Rest(); return nil }

func (s *title) Update(a *App, msg any) tea.Cmd {
	items := s.items(a)
	switch msg := msg.(type) {
	case Key:
		if msg.Name == "enter" || msg.Name == "right" {
			return items[min(s.at, len(items)-1)].open(a)
		}
		s.key(msg.Name, len(items), 5)
	case Click:
		if kind, n := tui.ParseID(msg.ID); kind == "menu" && n < len(items) {
			s.at = n
			return items[n].open(a)
		}
	case Wheel:
		s.move(sign(msg.By), len(items))
	}
	return nil
}

func sign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}

func (s *title) Draw(a *App, c *tui.Canvas) {
	th, t := a.th, a.scene()
	art.Sky(c, th, t, 3)
	w, h := c.W(), c.H()

	// A galaxy far behind, on the right.
	gw := min(w*6/10, 90)
	art.Galaxy(c.Sub(w-gw*3/4, h/2-gw/5, gw, gw*2/5), th.Palette("violet"), t, 1, 0.45, th.Light())

	y := max(h/8, 1)
	name := "LEAN VOYAGE"
	a.banner(c, y, name, t, th.Accent, th.Accent3, th.Accent2)
	c.PutCenter(y+art.LetterH, "A journey to the proofs of online learning and optimization", tui.FG(th.Dim))

	items := s.items(a)
	s.view(len(items), len(items))
	top := y + art.LetterH + 2
	room := h - top - 2
	step := 1
	if room >= len(items)*2+1 {
		step = 2
	}
	left := w/2 - 28
	if w < 90 {
		left = 6
	}
	for i, it := range items {
		yy := top + i*step
		id := tui.ID("menu", i)
		on := i == s.at
		style := tui.FG(th.Text)
		if a.hover == id {
			style = tui.FG(th.Bright)
		}
		c.Draw(left-2, yy, strings.Repeat(" ", tui.Width(it.label)+4), tui.Style{}) // no stars behind the words
		if on {
			c.Draw(left-2, yy, "▶", tui.FG(th.Accent2))
			style = tui.FG(th.Bright).With(tui.Bold)
		}
		end := c.Put(left, yy, it.label, style)
		c.Mark(id, left-2, yy, 24, 1)
		if on && it.about != "" {
			c.PutFit(max(end+3, left+19), yy, w-end-6, it.about, tui.FG(th.Dim))
		}
	}

	// The co-pilot, at the bottom right.
	if w >= 90 && h >= 28 {
		rx, ry := w-art.RobotW-8, h-art.RobotH-3
		art.Robot(c.Sub(rx, ry, art.RobotW, art.RobotH), th, art.Calm, t)
		rows := tui.WrapText(s.greeting(a), 34)
		wide := 0
		for _, r := range rows {
			wide = max(wide, tui.Width(r))
		}
		bx := rx - wide - 6
		box := c.Sub(bx, ry+1, wide+4, len(rows)+2)
		box.Fill(th.Panel)
		in := box.Frame("", tui.FG(th.Border), tui.Style{})
		for i, r := range rows {
			in.Draw(1, i, r, tui.FG(th.Text))
		}
		c.Draw(bx+wide+4, ry+2, "╶", tui.FG(th.Border))
	}
}

func (s *title) greeting(a *App) string {
	solved := 0
	for _, r := range a.St.Missions {
		if r.Stars > 0 {
			solved++
		}
	}
	streak := a.St.Streak(a.Now())
	played := len(a.St.Days) > 0 && a.St.Days[len(a.St.Days)-1] == a.Now().Format("2006-01-02")
	switch {
	case solved == 0:
		return "I am QED, your co-pilot. I check proofs. The engines are warm, Captain."
	case streak > 1 && !played:
		return fmt.Sprintf("%d days in a row. One mission today keeps it going.", streak)
	case streak > 1:
		return fmt.Sprintf("Day %d of the streak, already logged. Anything more is for the joy of it.", streak)
	}
	return fmt.Sprintf("%d mission%s in the log. The next one is marked on your map.", solved, plural(solved))
}
