package app

import (
	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/tui"
)

// settings changes how the game looks and behaves.
type settings struct{ list }

type option struct {
	name, about, value string
	change             func(by int)
}

func (s *settings) options(a *App) []option {
	set := &a.St.Settings
	toggle := func(b *bool) func(int) { return func(int) { *b = !*b } }
	say := func(b bool, yes, no string) string {
		if b {
			return yes
		}
		return no
	}
	return []option{
		{"Planet locks", "On: finish most of a planet to open the next one.", say(set.NoLocks, "Off", "On"), toggle(&set.NoLocks)},
		{"Theme", "Colours of the whole ship.", a.th.Name, func(by int) {
			for i := range art.Themes {
				if art.Themes[i].ID == a.th.ID {
					a.th = art.ThemeByID(art.Themes[(i+by+len(art.Themes))%len(art.Themes)].ID)
					break
				}
			}
			set.Theme = a.th.ID
		}},
		{"Motion", "Reduced: scenery stands still and nothing flashes.", say(set.ReducedMotion, "Reduced", "Full"), toggle(&set.ReducedMotion)},
		{"Characters", "Plain: simple ASCII frames and pictures. Lean's own symbols stay.", say(set.PlainASCII, "Plain ASCII", "Full"), toggle(&set.PlainASCII)},
		{"Story", "The short scenes between planets.", say(set.SkipStory, "Skipped", "Told"), toggle(&set.SkipStory)},
		{"Story so far", "Forget which scenes were shown, so that they play again.", "Replay", func(int) {
			clear(a.St.Seen)
			a.say("The scenes will play again as you travel.", art.Happy)
		}},
	}
}

func (s *settings) Name(*App) string { return "Settings" }
func (s *settings) Hints(*App) []Hint {
	return []Hint{{"up", "Choose"}, {"enter", "Change"}, {"esc", "Back"}}
}

func (s *settings) Update(a *App, msg any) tea.Cmd {
	opts := s.options(a)
	change := func(by int) { opts[s.at].change(by); a.keep() }
	switch msg := msg.(type) {
	case Key:
		if s.key(msg.Name, len(opts), 3) {
			return nil
		}
		switch msg.Name {
		case "enter", "right":
			change(1)
		case "left":
			change(-1)
		case "esc", "backspace":
			return a.pop()
		}
	case Click:
		if kind, i := tui.ParseID(msg.ID); kind == "option" && !msg.Drag {
			s.at = i
			change(1)
		}
	case Wheel:
		s.move(sign(msg.By), len(opts))
	}
	return nil
}

func (s *settings) Draw(a *App, c *tui.Canvas) {
	th, t := a.th, a.scene()
	art.Sky(c, th, t, 77)
	w := min(c.W()-4, 84)
	opts := s.options(a)
	h := min(3*len(opts)+2, c.H())
	box := a.panel(c.Sub((c.W()-w)/2, max((c.H()-h)/3, 0), w, h), "Settings", true)
	for i, o := range opts {
		y := 3 * i
		row := box.Sub(0, y, box.W(), 2)
		id := tui.ID("option", i)
		style := tui.FG(th.Text)
		if i == s.at {
			row.Fill(tui.Mix(th.Raised, th.Accent, 0.18))
			style = tui.FG(th.Bright).With(tui.Bold)
		} else if a.hover == id {
			row.Fill(th.Raised)
		}
		row.Draw(1, 0, o.name, style)
		row.PutRight(1, 0, "◀ "+o.value+" ▶", tui.FG(th.Accent).With(tui.Bold))
		row.PutFit(1, 1, row.W()-2, o.about, tui.FG(th.Dim))
		box.Mark(id, 0, y, box.W(), 2)
	}
	if free := c.H() - h - max((c.H()-h)/3, 0); free > art.RobotH+2 {
		art.Robot(c.Sub((c.W()-art.RobotW)/2, c.H()-art.RobotH-1, art.RobotW, art.RobotH), th, art.Happy, t)
	}
}
