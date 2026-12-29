package app

import (
	"fmt"
	"strings"

	"leanvoyage/content"
	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/editor"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

// stepper walks through a proof line by line with the goals around each line.
type stepper struct {
	source string
	steps  []content.Step // only lines that change something
	at     int
	since  float64
	auto   bool
}

func newStepper(source string, steps []content.Step, now float64) stepper {
	s := stepper{source: strings.TrimRight(source, "\n"), since: now}
	for _, st := range steps {
		if len(st.Before) > 0 && strings.Join(st.Before, "\n\n") != strings.Join(st.After, "\n\n") {
			s.steps = append(s.steps, st)
		}
	}
	return s
}

// step moves on or back and reports whether it could.
func (s *stepper) step(a *App, by int) bool {
	to := s.at + by
	if to < 0 || to >= len(s.steps) {
		return false
	}
	s.at, s.since = to, a.t
	return true
}

// last reports whether the final step is showing.
func (s *stepper) last() bool { return s.at >= len(s.steps)-1 }

// tick moves on by itself while playing.
func (s *stepper) tick(a *App) {
	if s.auto && a.t-s.since > 2.6 && !s.step(a, 1) {
		s.auto = false
	}
}

func parseGoals(raw []string) lean.Goals {
	g := lean.Goals{InProof: true}
	for _, r := range raw {
		g.Goals = append(g.Goals, lean.ParseGoal(r))
	}
	return g
}

// codeLines shows the proof: the current line is lit, later ones are quiet.
func (s *stepper) codeLines(a *App, w int) (lines []tui.Line, at int) {
	th := a.th
	cur, end := -1, -1
	if s.at < len(s.steps) {
		cur = s.steps[s.at].Line
		end = cur + strings.Count(s.steps[s.at].Text, "\n")
	}
	for i, l := range editor.Colored(th, s.source) {
		on := i >= cur && i <= end
		mark := "  "
		if i == cur {
			mark = "▶ "
			at = len(lines)
		}
		for k, r := range l.Wrap(max(w-3, 8), 4) {
			row := append(tui.Line{{Text: mark, Style: tui.FG(th.Accent2).With(tui.Bold)}}, r...)
			if k > 0 {
				row[0].Text = "  "
			}
			for j := range row {
				if on {
					if row[j].Style.BG == th.Warn { // a sorry
						row[j].Style.FG = th.Warn
					}
					row[j].Style.BG = tui.Mix(th.Panel, th.Accent, 0.2)
				} else if i > end {
					row[j].Style.FG = tui.Mix(row[j].Style.FG, th.Panel, 0.55)
				}
			}
			lines = append(lines, row)
		}
	}
	return lines, at
}

func (s *stepper) drawCode(a *App, c *tui.Canvas) {
	lines, at := s.codeLines(a, c.W()-1)
	p := pager{top: at - c.H()/2}
	p.draw(a, c, lines)
}

// drawGoals shows the goals before and after the line. New facts glow, facts
// that are gone are struck out.
func (s *stepper) drawGoals(a *App, before, after *tui.Canvas) {
	th := a.th
	st := s.steps[s.at]
	b, f := parseGoals(st.Before), parseGoals(st.After)
	old, now := factsOf(b), factsOf(f)
	age := a.t - s.since
	pulse := 0.0
	if !a.St.Settings.ReducedMotion {
		pulse = max(1-age/1.5, 0)
	}
	bl := a.goalLines(b, before.W()-2, func(x string) tui.Color {
		if now[x] {
			return 0
		}
		return tui.Mix(th.Panel, th.Bad, 0.16)
	})
	var p, q pager
	p.draw(a, before, bl)
	if len(f.Goals) == 0 && len(curriculum.Holes(st.Text)) > 0 {
		after.PutCenter(after.H()/2-1, "Not proved", tui.FG(th.Warn).With(tui.Bold))
		after.PutCenter(after.H()/2, "sorry only skips the goal", tui.FG(th.Dim))
		return
	}
	if len(f.Goals) == 0 {
		word := "No goals left"
		if !s.last() {
			word = "This goal is closed"
		}
		after.PutCenter(after.H()/2-1, "✓", tui.FG(th.Good).With(tui.Bold))
		after.PutCenter(after.H()/2, word, tui.FG(th.Good).With(tui.Bold))
		if pulse > 0 && s.last() {
			art.Burst(after, th, age, s.at)
		}
		return
	}
	q.draw(a, after, a.goalLines(f, after.W()-2, func(x string) tui.Color {
		if old[x] {
			return 0
		}
		return tui.Mix(th.Panel, th.Good, 0.18+0.3*pulse)
	}))
}

// draw lays out code and goals for the space there is.
func (s *stepper) draw(a *App, c *tui.Canvas) {
	th := a.th
	if len(s.steps) == 0 {
		s.drawCode(a, c)
		return
	}
	st := s.steps[s.at]
	label := fmt.Sprintf("Step %d of %d", s.at+1, len(s.steps))
	var code, goals *tui.Canvas
	if c.W() >= 104 {
		w := min(max(widest(strings.Split(s.source, "\n"))+8, c.W()/3), c.W()/2)
		code, goals = c.Sub(0, 0, w, c.H()), c.Sub(w, 0, c.W()-w, c.H())
	} else {
		h := min(strings.Count(s.source, "\n")+4, c.H()*2/5)
		code, goals = c.Sub(0, 0, c.W(), h), c.Sub(0, h, c.W(), c.H()-h)
	}
	s.drawCode(a, a.panel(code, label, true))
	// Side by side with the tactic between them, or stacked if tall and narrow.
	if goals.W() >= 60 {
		w := (goals.W() - 3) / 2
		left := a.panel(goals.Sub(0, 0, w, goals.H()-1), "Before", false)
		right := a.panel(goals.Sub(w+3, 0, goals.W()-w-3, goals.H()-1), "After", false)
		s.drawGoals(a, left, right)
		shift := int(a.scene()*5) % 3
		for i := range 3 {
			col := th.Border
			if i == shift {
				col = th.Accent2
			}
			goals.Draw(w+i, goals.H()/2, "▶", tui.FG(col))
		}
	} else {
		h := (goals.H() - 1) / 2
		s.drawGoals(a, a.panel(goals.Sub(0, 0, goals.W(), h), "Before", false),
			a.panel(goals.Sub(0, h, goals.W(), goals.H()-1-h), "After", false))
	}
	line := strings.TrimSpace(strings.SplitN(st.Text, "\n", 2)[0])
	l := tui.Line{{Text: " ▶ ", Style: tui.FG(th.Accent2).With(tui.Bold)}}
	if cl := editor.Colored(th, line); len(cl) > 0 {
		l = append(l, cl[0]...)
	}
	goals.PutLine(0, goals.H()-1, l)
}
