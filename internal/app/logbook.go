package app

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/game"
	"leanvoyage/internal/tui"
)

// logbook shows what the player has done.
type logbook struct{ pager }

func (s *logbook) Name(*App) string  { return "Logbook" }
func (s *logbook) Calm() bool        { return true }
func (s *logbook) Hints(*App) []Hint { return []Hint{{"up", "Scroll badges"}, {"esc", "Back"}} }
func (s *logbook) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Key:
		if !s.key(msg.Name, 6) && (msg.Name == "esc" || msg.Name == "backspace") {
			return a.pop()
		}
	case Wheel:
		s.top += msg.By
	}
	return nil
}

func (s *logbook) Draw(a *App, c *tui.Canvas) {
	th := a.th
	art.Sky(c, th, a.scene(), 60)
	st := a.St.Stats(a.Cat, a.Now())
	level, into, need := game.Level(a.St.XP())
	lw := min(max(c.W()/2, 38), 62)
	left := a.panel(c.Sub(0, 0, lw, c.H()), "Flight record", false)
	left.PutFit(0, 0, left.W(), game.Rank(level), tui.FG(th.Bright).With(tui.Bold))
	left.Draw(0, 1, fmt.Sprintf("Level %d", level), tui.FG(th.Accent))
	next := fmt.Sprintf("%d of %d XP to the next", into, need)
	left.PutRight(0, 1, next, tui.FG(th.Dim))
	left.Bar(0, 2, left.W(), float64(into)/float64(need), th.Raised, th.Accent3, th.Accent)
	rows := [][2]string{
		{"Missions solved", fmt.Sprintf("%d of %d", st.Solved, len(a.Cat.Missions()))},
		{"Solved without help", fmt.Sprint(st.Perfect)},
		{"Stars", fmt.Sprint(st.Stars)},
		{"Bosses beaten", fmt.Sprintf("%d of %d", st.Bosses, st.BossesTotal)},
		{"Planets charted", fmt.Sprint(len(st.Units))},
		{"Cards studied", fmt.Sprintf("%d of %d", st.Cards, len(a.Lib.Cards))},
		{"Checks run", fmt.Sprint(st.Checks)},
		{"Days in a row", fmt.Sprintf("%d, longest %d", st.Streak, st.Longest)},
	}
	for i, r := range rows {
		left.Draw(0, 4+i, r[0], tui.FG(th.Dim))
		left.Draw(22, 4+i, r[1], tui.FG(th.Text))
	}
	y := 5 + len(rows)
	if left.H()-y >= 9 {
		s.calendar(a, left.Sub(0, y, left.W(), 9))
		y += 10
	}
	for _, cr := range a.Cat.Courses {
		if y >= left.H() {
			break
		}
		p := a.St.CourseProgress(cr)
		left.PutFit(0, y, 26, cr.Title, tui.FG(th.Text))
		w := max(left.W()-27-6, 4)
		left.Bar(27, y, w, float64(p.Done)/float64(max(p.Total, 1)), th.Raised, th.Accent3, th.Good)
		left.PutRight(0, y, fmt.Sprintf("%d%%", percent(p.Done, p.Total)), tui.FG(th.Dim))
		y++
	}

	right := a.panel(c.Sub(lw, 0, c.W()-lw, c.H()), fmt.Sprintf("Badges %d of %d", len(a.St.Achievements), len(game.Achievements)), true)
	var lines []tui.Line
	for _, x := range game.Achievements {
		when, have := a.St.Achievements[x.ID]
		mark, name, how := tui.FG(th.Faint), tui.FG(th.Dim), tui.FG(th.Dim)
		g := "☆"
		note := x.How
		if have {
			g, mark, name, how = "★", tui.FG(th.Star), tui.FG(th.Bright).With(tui.Bold), tui.FG(th.Text)
		}
		title := tui.Line{{Text: g + " ", Style: mark}, {Text: x.Name, Style: name}}
		if have {
			title = append(title, tui.Span{Text: "  " + when.Format("2 Jan 2006"), Style: tui.FG(th.Dim)})
		}
		lines = append(lines, title)
		for _, l := range tui.WrapText(note, right.W()-5) {
			lines = append(lines, tui.Line{{Text: "  " + l, Style: how}})
		}
	}
	s.pager.draw(a, right, lines)
}

// calendar marks the days with a solved mission, a column per week.
func (s *logbook) calendar(a *App, c *tui.Canvas) {
	th := a.th
	played := map[string]bool{}
	for _, d := range a.St.Days {
		played[d] = true
	}
	now := a.Now()
	weeks := min((c.W()-5)/2, 26)
	day := (int(now.Weekday()) + 6) % 7 // Monday first
	start := time.Date(now.Year(), now.Month(), now.Day()-day-7*(weeks-1), 12, 0, 0, 0, now.Location())
	lastMonth, free := time.Month(0), 0
	for w := range weeks {
		for d := range 7 {
			when := start.AddDate(0, 0, 7*w+d)
			if d == 0 && when.Month() != lastMonth && 5+2*w >= free {
				free = c.Draw(5+2*w, 0, when.Format("Jan"), tui.FG(th.Dim)) + 1
				lastMonth = when.Month()
			}
			if when.After(now) && when.Format("2006-01-02") != now.Format("2006-01-02") {
				continue
			}
			g, st := "·", tui.FG(th.Faint)
			if played[when.Format("2006-01-02")] {
				g, st = "■", tui.FG(th.Good)
			}
			c.Draw(5+2*w, 1+d, g, st)
		}
	}
	for d, n := range []string{"Mon", "", "Wed", "", "Fri", "", "Sun"} {
		c.Draw(0, 1+d, n, tui.FG(th.Dim))
	}
}
