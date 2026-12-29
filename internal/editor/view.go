package editor

import (
	"strconv"

	"leanvoyage/internal/art"
	"leanvoyage/internal/tui"
)

// Severity of a mark.
type Severity int

const (
	Bad Severity = iota
	Warn
	Info
)

// Mark is a message from Lean about a place in the text.
type Mark struct {
	Start, End Pos
	Severity   Severity
	Message    string
}

// Color is how a kind of code looks in a theme.
func Color(th *art.Theme, k Kind) tui.Style { return color(th, k).With(tui.Exact) }

func color(th *art.Theme, k Kind) tui.Style {
	switch k {
	case Keyword:
		return tui.FG(th.Keyword)
	case Tactic:
		return tui.FG(th.Tactic).With(tui.Bold)
	case Type:
		return tui.FG(th.Type)
	case Literal:
		return tui.FG(th.Literal)
	case Comment:
		return tui.FG(th.Comment).With(tui.Italic)
	case Symbol:
		return tui.FG(th.Symbol)
	case Hole:
		return tui.Style{FG: th.BG, BG: th.Warn, Attr: tui.Bold}
	case Name:
		return tui.FG(th.Bright).With(tui.Bold)
	case Command:
		return tui.FG(th.Accent3)
	}
	return tui.FG(th.Text)
}

// Colored turns code into styled lines, for guides, cards and answers.
func Colored(th *art.Theme, code string) []tui.Line {
	lines := split(code)
	var out []tui.Line
	for n, toks := range Highlight(lines) {
		var l tui.Line
		at := 0
		add := func(to int, k Kind) {
			if to > at {
				l = append(l, tui.Span{Text: string(lines[n][at:to]), Style: Color(th, k)})
				at = to
			}
		}
		for _, t := range toks {
			add(t.From, Plain)
			add(t.To, t.Kind)
		}
		add(len(lines[n]), Plain)
		out = append(out, l)
	}
	return out
}

func (e *Editor) highlighted() [][]Token {
	if e.tokensV != e.version {
		e.tokens, e.tokensV = Highlight(e.lines), e.version
	}
	return e.tokens
}

func (e *Editor) gutter() int {
	return max(len(strconv.Itoa(e.LineBase+len(e.lines)-1)), 2) + 2
}

// Draw paints the visible part. It returns the cursor's place in the window, or
// ok=false when the cursor is scrolled out of sight.
func (e *Editor) Draw(c *tui.Canvas, th *art.Theme, focused bool) (x, y int, ok bool) {
	g := e.gutter()
	e.width, e.height = max(c.W()-g-1, 10), max(c.H(), 1)
	rows := e.layout()
	here, cx := e.place(rows, e.cur)
	if e.follow {
		margin := min(2, (e.height-1)/2)
		e.top = max(min(e.top, here-margin), here+margin-e.height+1)
		e.follow = false
	}
	e.top = min(max(e.top, 0), max(len(rows)-e.height, 0))

	toks := e.highlighted()
	from, to, marked := e.Selection()
	worst := map[int]Severity{}
	for _, m := range e.Marks {
		if s, seen := worst[m.Start.Line]; !seen || m.Severity < s {
			worst[m.Start.Line] = m.Severity
		}
	}
	tone := func(s Severity) tui.Color { return []tui.Color{th.Bad, th.Warn, th.Accent}[s] }
	for y := 0; y < c.H() && e.top+y < len(rows); y++ {
		r := rows[e.top+y]
		if r.line == e.cur.Line && focused {
			c.Sub(0, y, c.W()-1, 1).Tint(tui.Mix(th.Panel, th.Raised, 0.55))
		}
		number := tui.FG(th.Faint)
		if r.line == e.cur.Line {
			number = tui.FG(th.Dim)
		}
		if s, bad := worst[r.line]; bad {
			number = tui.FG(tone(s)).With(tui.Bold)
			if r.from == 0 {
				c.Draw(0, y, []string{"●", "▲", "·"}[s], tui.FG(tone(s)))
			}
		}
		if r.from == 0 {
			n := strconv.Itoa(e.LineBase + r.line)
			c.Draw(g-1-len(n), y, n, number)
		}
		line := e.lines[r.line]
		x := g + r.indent
		t := 0
		for col := r.from; col < r.to; col++ {
			for t < len(toks[r.line]) && toks[r.line][t].To <= col {
				t++
			}
			style := Color(th, Plain)
			if t < len(toks[r.line]) && toks[r.line][t].From <= col {
				style = Color(th, toks[r.line][t].Kind)
			}
			p := Pos{r.line, col}
			for i := range e.Marks {
				m := &e.Marks[i]
				if !p.before(m.Start) && p.before(m.End) && m.Severity != Info {
					style.Attr |= tui.Curly
					if style.Line == 0 || m.Severity == Bad {
						style.Line = tone(m.Severity)
					}
				}
			}
			if marked && !p.before(from) && p.before(to) {
				if style.BG == th.Warn { // a sorry: its dark letters would vanish
					style.FG = th.Warn
				}
				style.BG = tui.Mix(th.Raised, th.Accent, 0.30)
			}
			if e.abbreviation != nil && r.line == e.cur.Line && col >= e.abbreviation.Col && col < e.cur.Col {
				style = tui.FG(th.Accent).With(tui.Underline | tui.Exact)
			}
			x = c.Draw(x, y, string(line[col]), style)
		}
	}
	c.Scrollbar(c.W()-1, 0, c.H(), e.top, len(rows), tui.FG(th.Dim), tui.FG(th.Border))
	if here < e.top || here >= e.top+c.H() {
		return 0, 0, false
	}
	return g + cx, here - e.top, true
}

// Scroll moves the view without moving the cursor.
func (e *Editor) Scroll(by int) {
	e.top = min(max(e.top+by, 0), max(len(e.layout())-e.height, 0))
}

// Click puts the cursor at a place in the window. extend grows the selection,
// for dragging.
func (e *Editor) Click(x, y int, extend bool) {
	e.Finish()
	e.move(e.posAt(e.layout(), e.top+y, x-e.gutter()), extend)
}

// PosAt is the text position at a place in the window.
func (e *Editor) PosAt(x, y int) Pos { return e.posAt(e.layout(), e.top+y, x-e.gutter()) }

// MarkAt finds the message at the cursor, or else on its line.
func (e *Editor) MarkAt(p Pos) *Mark {
	var line *Mark
	for i := range e.Marks {
		m := &e.Marks[i]
		if !p.before(m.Start) && !m.End.before(p) {
			return m
		}
		if m.Start.Line == p.Line && (line == nil || m.Severity < line.Severity) {
			line = m
		}
	}
	return line
}
