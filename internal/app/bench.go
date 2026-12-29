package app

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/editor"
	"leanvoyage/internal/engine"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

// bench is an editor wired to Lean: what you type, what is left to prove, and
// what Lean says about it. Missions and the lab share it.
type bench struct {
	paper
	pack   *curriculum.Pack
	doc    string
	ed     *editor.Editor
	prefix string // hidden start of the file: imports and lesson
	whole  bool   // the editor shows the hidden part too

	phase engine.Phase
	from  int
	fault error

	items []lean.Diagnostic // in file positions
	goals lean.Goals
	have  bool
	fresh map[string]bool // facts and goals that just appeared
	since float64

	sentText int
	sentAt   editor.Pos
	sent     bool
	pane     pager
	hidden   bool // the suggestion box was closed
}

func newBench(p *curriculum.Pack, doc, path, prefix, body string) bench {
	b := bench{paper: paper{path: path, disk: prefix + body}, pack: p, doc: doc, prefix: prefix, ed: editor.New(body)}
	b.written = b.ed.Version()
	b.ed.LineBase = 1 + strings.Count(prefix, "\n")
	return b
}

func (b *bench) offset() int {
	if b.whole {
		return 0
	}
	return strings.Count(b.prefix, "\n")
}

// text is the whole file.
func (b *bench) text() string {
	if b.whole {
		return b.ed.Text()
	}
	return b.prefix + b.ed.Text()
}

// toggleWhole shows or hides the imports and the lesson comment.
func (b *bench) toggleWhole() {
	cur := b.ed.Cursor()
	if b.whole {
		body, ok := strings.CutPrefix(b.ed.Text(), b.prefix)
		if !ok { // the hidden part was edited, so split again
			s := curriculum.Split(b.ed.Text())
			b.prefix, body = s.Prefix, s.Body
		}
		b.whole = false
		b.ed = editor.New(body)
		b.ed.LineBase = 1 + b.offset()
		cur.Line -= b.offset()
	} else {
		cur.Line += b.offset()
		b.ed = editor.New(b.text())
		b.whole = true
	}
	b.ed.SetCursor(cur)
	b.sent = false
	b.written = -1 // a new editor counts its versions from the start
	b.mark()
}

// sync tells Lean about edits and asks for the goal at the cursor.
func (b *bench) sync(a *App) {
	if b.sent && b.sentText == b.ed.Version() && b.sentAt == b.ed.Cursor() {
		return
	}
	if !b.sent || b.sentText != b.ed.Version() {
		a.Lean.Show(b.pack, b.doc, b.text())
		if b.sent { // messages further down may have moved
			line := b.ed.Cursor().Line + b.offset()
			var kept []lean.Diagnostic
			for _, d := range b.items {
				if d.End.Line < line {
					kept = append(kept, d)
				}
			}
			b.items = kept
			b.mark()
		}
	}
	b.sent, b.sentText, b.sentAt = true, b.ed.Version(), b.ed.Cursor()
	a.Lean.Ask(b.doc, b.askAt())
}

// askAt is where to ask for the goal. On a sorry it is the start of the word,
// since behind it Lean says that nothing is left to prove.
func (b *bench) askAt() lean.Pos {
	p := b.ed.Cursor()
	for _, h := range curriculum.Holes(b.ed.Text()) {
		if h.Line == p.Line && p.Col >= h.Col && p.Col <= h.Col+len("sorry") {
			p.Col = h.Col
		}
	}
	return lean.Pos{Line: p.Line + b.offset(), Col: p.Col}
}

// hear takes a message from the engine and reports whether it was for us.
func (b *bench) hear(a *App, msg any) bool {
	switch msg := msg.(type) {
	case engine.Status:
		if msg.Doc != b.doc {
			return false
		}
		b.phase, b.from, b.fault = msg.Phase, msg.From, msg.Err
	case engine.Report:
		if msg.Doc != b.doc || msg.Text != b.text() {
			return false
		}
		b.items = nil
		for _, d := range msg.Items {
			if !strings.HasPrefix(d.Message, "declaration uses") { // the holes are plain to see
				b.items = append(b.items, d)
			}
		}
		b.mark()
	case engine.GoalAt:
		if msg.Doc != b.doc || msg.Text != b.text() {
			return false
		}
		old := factsOf(b.goals)
		b.fresh = map[string]bool{}
		if b.have {
			for f := range factsOf(msg.Goals) {
				if !old[f] {
					b.fresh[f] = true
				}
			}
			if len(b.fresh) > 0 {
				b.since = a.t
			}
		}
		b.goals, b.have = msg.Goals, true
	default:
		return false
	}
	return true
}

func factsOf(g lean.Goals) map[string]bool {
	out := map[string]bool{}
	for _, goal := range g.Goals {
		for _, h := range goal.Hyps {
			out[h.Names+" : "+h.Type] = true
		}
		out["⊢ "+goal.Target] = true
	}
	return out
}

// mark puts the messages into the editor.
func (b *bench) mark() {
	b.ed.Marks = nil
	off := b.offset()
	for _, d := range b.items {
		if d.End.Line < off {
			continue
		}
		at := func(p lean.Pos) editor.Pos { return editor.Pos{Line: max(p.Line-off, 0), Col: p.Col} }
		sev := editor.Severity(d.Severity - lean.Error)
		b.ed.Marks = append(b.ed.Marks, editor.Mark{Start: at(d.Start), End: at(d.End), Severity: sev, Message: d.Message})
	}
}

// onHole reports whether the cursor is on a sorry.
func (b *bench) onHole() bool {
	p := b.ed.Cursor()
	return slices.ContainsFunc(curriculum.Holes(b.ed.Text()), func(h curriculum.Hole) bool {
		return h.Line == p.Line && p.Col >= h.Col && p.Col <= h.Col+len("sorry")
	})
}

// nextHole selects the next sorry after the cursor, so that typing replaces it.
func (b *bench) nextHole() bool {
	holes := curriculum.Holes(b.ed.Text())
	if len(holes) == 0 {
		return false
	}
	cur := b.ed.Cursor()
	pick := holes[0]
	for _, h := range holes {
		if h.Line > cur.Line || h.Line == cur.Line && h.Col >= cur.Col {
			pick = h
			break
		}
	}
	b.ed.SelectWord(editor.Pos{Line: pick.Line, Col: pick.Col + 1})
	return true
}

// edit passes keys, clicks and pastes to the editor.
func (b *bench) edit(a *App, msg any) (handled bool, cmd tea.Cmd) {
	switch msg := msg.(type) {
	case Key:
		clip := b.ed.Clip
		if handled = b.ed.Key(msg.Name, msg.Text); handled && b.ed.Clip != clip && b.ed.Clip != "" {
			cmd = tea.SetClipboard(b.ed.Clip)
		}
	case Paste:
		b.ed.Insert(msg.Text)
		handled = true
	case Click:
		if msg.ID == "editor" {
			if msg.Double {
				b.ed.SelectWord(b.ed.PosAt(msg.X, msg.Y))
			} else {
				b.ed.Click(msg.X, msg.Y, msg.Drag)
			}
			handled = true
		}
	case Wheel:
		if msg.ID == "editor" {
			b.ed.Scroll(msg.By)
			handled = true
		}
	}
	b.sync(a)
	return handled, cmd
}

func (b *bench) drawEditor(a *App, c *tui.Canvas, title string, focused bool) {
	box := a.panel(c, title, focused)
	box = c.Inset(1, 1)
	x, y, ok := b.ed.Draw(box, a.th, focused)
	box.Mark("editor", 0, 0, box.W(), box.H())
	if focused && ok {
		a.showCursor(box, x, y)
	}
	typed, options := b.ed.Abbreviation(6)
	if !focused || !ok || typed == "" {
		return
	}
	// Suggestions for \to and friends, below or above the cursor.
	th := a.th
	w := 0
	for _, o := range options {
		w = max(w, tui.Width(o.Abbreviation)+tui.Width(o.Symbol)+5)
	}
	text := ""
	if len(options) == 0 {
		text = "no such symbol"
		w = len(text) + 2
	}
	w = max(w, 18)
	h := max(len(options), 1) + 1
	py := y + 1
	if py+h > box.H() {
		py = max(y-h, 0)
	}
	list := box.Sub(min(max(x-1, 0), max(box.W()-w, 0)), py, w, h)
	list.Fill(th.Raised)
	if text != "" {
		list.Draw(1, 0, text, tui.FG(th.Dim))
		return
	}
	for i, o := range options {
		st := tui.FG(th.Text)
		if i == 0 {
			list.Sub(0, 0, w, 1).Fill(tui.Mix(th.Raised, th.Accent, 0.3))
			st = tui.FG(th.Bright).With(tui.Bold)
		}
		list.Draw(1, i, o.Symbol, tui.FG(th.Accent).With(tui.Bold))
		list.Draw(4, i, o.Abbreviation, st)
	}
	list.Draw(1, h-1, "tab or space", tui.FG(th.Dim).With(tui.Italic))
}

// goalLines lays out goals for a width. glow marks what just changed.
func (a *App) goalLines(g lean.Goals, w int, glow func(fact string) tui.Color) []tui.Line {
	th := a.th
	var out []tui.Line
	n := len(g.Goals)
	for i, goal := range g.Goals {
		if n > 1 || goal.Case != "" {
			l := tui.Line{}
			if n > 1 {
				l = append(l, tui.Span{Text: fmt.Sprintf("Goal %d of %d  ", i+1, n), Style: tui.FG(th.Goal).With(tui.Bold)})
			}
			if goal.Case != "" {
				l = append(l, tui.Span{Text: "case " + goal.Case, Style: tui.FG(th.Dim).With(tui.Italic)})
			}
			out = append(out, l)
		}
		if n > 3 && i >= 2 { // only the targets of goals far down
			out = append(out, a.fact("⊢ ", goal.Target, tui.FG(th.Goal).With(tui.Bold), w, 0)...)
			continue
		}
		for _, h := range goal.Hyps {
			if strings.HasPrefix(h.Names, "inst✝") {
				continue // instances without a name only take up room
			}
			value := h.Type
			if h.Value != "" {
				value += " := " + h.Value
			}
			tone := glow(h.Names + " : " + h.Type)
			out = append(out, a.fact(h.Names+" : ", value, tui.FG(th.Accent), w, tone)...)
		}
		out = append(out, a.fact("⊢ ", goal.Target, tui.FG(th.Goal).With(tui.Bold), w, glow("⊢ "+goal.Target))...)
		if i < n-1 {
			out = append(out, nil)
		}
	}
	return out
}

// fact is one line of a goal, wrapped and coloured.
func (a *App) fact(head, body string, headStyle tui.Style, w int, tone tui.Color) []tui.Line {
	var out []tui.Line
	for i, code := range editor.Colored(a.th, body) {
		l := code
		if i == 0 {
			l = append(tui.Line{{Text: head, Style: headStyle}}, code...)
		}
		out = append(out, l.Wrap(w, min(tui.Width(head)+2, 6))...)
	}
	if tone != 0 {
		for _, l := range out {
			for i := range l {
				l[i].Style.BG = tone
			}
		}
	}
	return out
}

// goalPane lists what is left at the cursor.
func (b *bench) goalPane(a *App, w int) []tui.Line {
	th := a.th
	dim := tui.FG(th.Dim)
	words := func(s string) []tui.Line { return a.markdown(s, w) }
	switch {
	case b.phase == engine.Failed && b.fault != nil:
		return words("**Lean is not running.**\n\n" + b.fault.Error() + "\n\nYou can still edit and check.")
	case !b.have && b.pack.Mathlib:
		return append([]tui.Line{{{Text: spinner(a.t) + " Engines warming", Style: tui.FG(th.Accent).With(tui.Bold)}}, nil},
			words("Mathlib takes several seconds to load the first time. The editor is ready now, so start reading or typing.")...)
	case !b.have:
		return []tui.Line{{{Text: spinner(a.t) + " Lean is starting", Style: tui.FG(th.Accent)}}}
	}
	if len(b.goals.Goals) == 0 {
		if b.goals.InProof {
			return append([]tui.Line{{{Text: "✓ No goals here", Style: tui.FG(th.Good).With(tui.Bold)}}, nil},
				words("This branch of the proof is complete.")...)
		}
		out := append(tui.Line{{Text: "Nothing to prove at the cursor.", Style: dim}}.Wrap(w, 0), nil)
		if len(curriculum.Holes(b.ed.Text())) == 0 {
			return out[:len(out)-1]
		}
		next := tui.Line{{Text: "^N", Style: tui.FG(th.Accent).With(tui.Bold)}, {Text: " jumps to the next sorry.", Style: dim}}
		return append(out, next.Wrap(w, 0)...)
	}
	var out []tui.Line
	if !b.goals.InProof {
		out = append(out, tui.Line{{Text: "A term of this type goes here", Style: dim.With(tui.Italic)}}.Wrap(w, 0)...)
	}
	age := a.t - b.since
	return append(out, a.goalLines(b.goals, w, func(f string) tui.Color {
		if !b.fresh[f] || age > 2.5 {
			return 0
		}
		return tui.Mix(tui.Mix(th.Panel, th.Good, 0.35), th.Panel, age/2.5)
	})...)
}

func spinner(t float64) string { return string([]rune("◐◓◑◒")[int(t*6)%4]) }

// message finds what Lean says at the cursor, or else the worst thing it says
// anywhere.
func (b *bench) message() *editor.Mark {
	if m := b.ed.MarkAt(b.ed.Cursor()); m != nil {
		return m
	}
	for _, sev := range []editor.Severity{editor.Bad, editor.Warn, editor.Info} {
		for i := range b.ed.Marks {
			if b.ed.Marks[i].Severity == sev {
				return &b.ed.Marks[i]
			}
		}
	}
	return nil
}

// messageLines explains a message in plain words, then quotes Lean.
func (b *bench) messageLines(a *App, m *editor.Mark, w int) []tui.Line {
	th := a.th
	var out []tui.Line
	where := fmt.Sprintf("line %d", m.Start.Line+b.ed.LineBase)
	head := tui.Line{{Text: "● Error ", Style: tui.FG(th.Bad).With(tui.Bold)}, {Text: where, Style: tui.FG(th.Dim)}}
	switch m.Severity {
	case editor.Warn:
		head[0] = tui.Span{Text: "▲ Warning ", Style: tui.FG(th.Warn).With(tui.Bold)}
	case editor.Info:
		head[0] = tui.Span{Text: "Lean says ", Style: tui.FG(th.Accent).With(tui.Bold)}
	}
	out = append(out, head)
	if note := a.Lib.Explain(m.Message); note != nil {
		out = append(out, a.noteLines(note, w)...)
		out = append(out, nil, tui.Line{{Text: "Lean's words", Style: tui.FG(th.Dim).With(tui.Italic)}})
	}
	for _, l := range strings.Split(strings.TrimSpace(m.Message), "\n") {
		out = append(out, tui.Line{{Text: l, Style: tui.FG(th.Dim)}}.Wrap(w, 2)...)
	}
	return out
}

// noteLines lays out an error note: what is wrong, a picture, what to try.
func (a *App) noteLines(note *content.ErrorNote, w int) []tui.Line {
	th := a.th
	out := tui.Line(a.inline(note.Title, tui.FG(th.Bright).With(tui.Bold))).Wrap(w, 0)
	out = append(out, a.markdown(note.Plain, w)...)
	if len(note.Picture) > 0 && widest(note.Picture) <= w {
		out = append(out, nil)
		for _, p := range note.Picture {
			out = append(out, tui.Line{{Text: p, Style: tui.FG(th.Accent3)}})
		}
	}
	for i, t := range note.Try {
		if i == 0 {
			out = append(out, nil)
		}
		l := append(tui.Line{{Text: "▶ ", Style: tui.FG(th.Good)}}, a.inline(t, tui.FG(th.Text))...)
		out = append(out, l.Wrap(w, 2)...)
	}
	return out
}

func widest(lines []string) int {
	w := 0
	for _, l := range lines {
		w = max(w, tui.Width(l))
	}
	return w
}

// drawGoal draws the goal pane with the message below it.
func (b *bench) drawGoal(a *App, c *tui.Canvas, focused bool) {
	title := "Goal"
	if b.phase == engine.Busy || b.phase == engine.Warming && b.have {
		title = "Goal " + spinner(a.t)
	}
	box := a.panel(c, title, focused)
	box.Mark("goal", 0, 0, box.W(), box.H())
	lines := b.goalPane(a, box.W()-2)
	if m := b.message(); m != nil {
		if len(lines) > 0 {
			lines = append(lines, nil, tui.Line{{Text: strings.Repeat("─", box.W()-2), Style: tui.FG(a.th.Border)}})
		}
		lines = append(lines, b.messageLines(a, m, box.W()-2)...)
	}
	b.pane.draw(a, box, lines)
}

// symbolHint tells how to type the special character at the cursor.
func (b *bench) symbolHint() string {
	p := b.ed.Cursor()
	l := []rune(b.ed.Line(p.Line))
	for _, c := range []int{p.Col, p.Col - 1} {
		if c >= 0 && c < len(l) {
			if how := editor.HowToType(string(l[c])); how != "" {
				return string(l[c]) + " is typed " + how
			}
		}
	}
	return ""
}
