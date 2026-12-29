package app

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/engine"
	"leanvoyage/internal/tui"
)

// replay plays a proof back with the goals Lean reports at every line.
type replay struct {
	stepper
	title, kind string
	pack        *curriculum.Pack
	doc, text   string
	skip        int // hidden lines at the start of the file
	body        string
	waiting     bool
	err         error
}

func newReplay(a *App, title string, pack *curriculum.Pack, text, kind string, steps []content.Step) *replay {
	src := curriculum.Split(text)
	body := strings.TrimLeft(src.Body, "\n")
	s := &replay{title: title, kind: kind, pack: pack, doc: "replay:" + title + ":" + kind, text: text, body: body,
		skip: strings.Count(text, "\n") - strings.Count(body, "\n")}
	s.stepper = newStepper(body, steps, a.t)
	s.waiting = steps == nil
	return s
}

func (s *replay) Name(*App) string { return "Replay" }
func (s *replay) Hints(*App) []Hint {
	return []Hint{{"right", "Step"}, {"p", "Play or pause"}, {"home", "From the start"}, {"esc", "Back"}}
}

func (s *replay) Enter(a *App) tea.Cmd {
	if s.waiting {
		a.Lean.Trace(s.pack, s.doc, s.text)
	}
	return nil
}

func (s *replay) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Tick:
		s.tick(a)
	case engine.Status:
		if msg.Doc == s.doc && msg.Phase == engine.Failed {
			s.waiting, s.err = false, msg.Err
		}
	case engine.Traced:
		if msg.Doc != s.doc || !s.waiting {
			return nil
		}
		s.waiting, s.err = false, msg.Err
		var steps []content.Step
		for _, t := range msg.Steps {
			if t.Line >= s.skip {
				steps = append(steps, content.Step{Line: t.Line - s.skip, Text: t.Text, Before: t.Before, After: t.After})
			}
		}
		s.stepper = newStepper(s.body, steps, a.t)
	case Key:
		s.auto = s.auto && msg.Name == "p"
		switch msg.Name {
		case "right", "down", "enter":
			s.step(a, 1)
		case "left", "up":
			s.step(a, -1)
		case "p":
			s.auto = !s.auto
			if s.auto && s.last() {
				s.at = 0
			}
			s.since = a.t
		case "home":
			s.at, s.since = 0, a.t
		case "end":
			s.at, s.since = max(len(s.steps)-1, 0), a.t
		case "esc", "backspace", "f3":
			return a.pop()
		}
	case Wheel:
		s.step(a, sign(msg.By))
	}
	return nil
}

func (s *replay) Draw(a *App, c *tui.Canvas) {
	th := a.th
	head := c.Draw(1, 0, s.title, tui.FG(th.Bright).With(tui.Bold))
	c.Draw(head+2, 0, s.kind, tui.FG(th.Dim).With(tui.Italic))
	if s.auto {
		c.PutRight(1, 0, "▶ playing", tui.FG(th.Accent2))
	}
	area := c.Sub(0, 1, c.W(), c.H()-1)
	switch {
	case s.waiting:
		note := " Asking Lean for the goals at every line"
		if s.pack.Mathlib {
			note += ". Mathlib may still be loading"
		}
		area.PutCenter(area.H()/2, spinner(a.t)+note, tui.FG(th.Accent))
	case len(s.steps) == 0:
		text := "There are no tactic steps to replay here. This code is written as terms, or it does not compile yet."
		if s.err != nil {
			text = "Lean could not replay this: " + s.err.Error()
		}
		box := a.panel(area, "Nothing to replay", false)
		for i, l := range tui.WrapText(text, box.W()-2) {
			box.Draw(1, 1+i, l, tui.FG(th.Text))
		}
	default:
		s.draw(a, area)
	}
}
