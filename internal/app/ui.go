package app

import (
	"maps"
	"slices"
	"strings"

	"leanvoyage/content"
	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// panel draws a titled box and returns the space inside, with a margin.
func (a *App) panel(c *tui.Canvas, title string, focused bool) *tui.Canvas {
	c.Fill(a.th.Panel)
	border, label := tui.FG(a.th.Border), tui.FG(a.th.Dim)
	if focused {
		border, label = tui.FG(a.th.Accent), tui.FG(a.th.Bright).With(tui.Bold)
	}
	return c.Frame(title, border, label).Inset(1, 0)
}

// button draws a clickable label and returns the column after it.
func (a *App) button(c *tui.Canvas, x, y int, id, label string, focused bool) int {
	s := tui.Style{FG: a.th.Text, BG: a.th.Raised}
	if a.hover == id {
		s.BG = tui.Mix(a.th.Raised, a.th.Accent, 0.25)
	}
	if focused {
		s = tui.Style{FG: a.th.BG, BG: a.th.Accent, Attr: tui.Bold}
	}
	text := "  " + label + "  "
	c.Mark(id, x, y, tui.Width(text), 1)
	return c.Put(x, y, text, s)
}

// list is a scrolling choice.
type list struct {
	at, top int
}

func (l *list) move(by, n int) { l.at = min(max(l.at+by, 0), max(n-1, 0)) }

// key handles the usual movement keys.
func (l *list) key(name string, n, page int) bool {
	switch name {
	case "up":
		l.move(-1, n)
	case "down":
		l.move(1, n)
	case "pgup":
		l.move(-page, n)
	case "pgdown":
		l.move(page, n)
	case "home":
		l.move(-n, n)
	case "end":
		l.move(n, n)
	default:
		return false
	}
	return true
}

// view returns the first visible row for a window of h rows.
func (l *list) view(n, h int) int {
	l.move(0, n)
	margin := min(1, (h-1)/2)
	l.top = max(min(l.top, l.at-margin), l.at+margin-h+1)
	l.top = min(max(l.top, 0), max(n-h, 0))
	return l.top
}

// pager scrolls text.
type pager struct{ top int }

func (p *pager) key(name string, page int) bool {
	switch name {
	case "up":
		p.top--
	case "down":
		p.top++
	case "pgup":
		p.top -= page
	case "pgdown", "space":
		p.top += page
	case "home":
		p.top = 0
	case "end":
		p.top = 1 << 20
	default:
		return false
	}
	return true
}

// draw writes the visible lines with a scrollbar at the right edge.
func (p *pager) draw(a *App, c *tui.Canvas, lines []tui.Line) {
	p.top = min(max(p.top, 0), max(len(lines)-c.H(), 0))
	for y := 0; y < c.H() && p.top+y < len(lines); y++ {
		l := lines[p.top+y]
		if len(l) > 0 && l[0].Style.BG != 0 { // code blocks have their own ground
			c.Sub(0, y, c.W()-2, 1).Fill(l[0].Style.BG)
		}
		c.PutLine(0, y, l)
	}
	c.Scrollbar(c.W()-1, 0, c.H(), p.top, len(lines), tui.FG(a.th.Dim), tui.FG(a.th.Border))
}

func (a *App) unitTitle(u *curriculum.Unit) string {
	if s := a.Lib.Stories[u.Course.ID].Units[u.ID].Title; s != "" {
		return s
	}
	if u.Title != "" {
		return u.Title
	}
	return strings.ReplaceAll(u.ID, "_", " ")
}

func (a *App) unitStory(u *curriculum.Unit) content.UnitStory {
	s := a.Lib.Stories[u.Course.ID].Units[u.ID]
	if s.Biome == "" {
		names := slices.Sorted(maps.Keys(content.Biomes))
		s.Biome = names[u.Index%len(names)]
	}
	if s.Planet == "" {
		s.Planet = a.unitTitle(u)
	}
	return s
}

func (a *App) galaxy(c *curriculum.Course) content.Galaxy {
	g := a.Lib.Stories[c.ID].Galaxy
	if g.Name == "" {
		g.Name = c.Title
	}
	return g
}

// drawDiagram paints one frame of a concept diagram.
func (a *App) drawDiagram(c *tui.Canvas, d *content.Diagram, frame int) {
	f := d.Frames[frame]
	for y, line := range f.Lines {
		x := 0
		for line != "" {
			i := strings.IndexByte(line, ' ')
			if i == 0 {
				line = line[1:]
				x++
				continue
			}
			word := line
			if i > 0 {
				word = line[:i]
			}
			x = c.PutLine(x, y, a.paintWord(word, d.Paint))
			line = line[len(word):]
		}
	}
}

// paintWord colours a word of a picture. Words may touch frames or brackets.
func (a *App) paintWord(word string, paint map[string]string) tui.Line {
	plain := tui.FG(a.th.Text)
	role := func(w string) (tui.Style, bool) {
		r, ok := paint[w]
		if ok {
			return tui.FG(a.th.Role(r)).With(tui.Bold), true
		}
		return plain, false
	}
	if s, ok := role(word); ok {
		return tui.Line{{Text: word, Style: s}}
	}
	core := strings.Trim(word, "()[]{},.;:│║┃⟨⟩?!\"`")
	if s, ok := role(core); ok && core != "" {
		before, after, _ := strings.Cut(word, core)
		return tui.Line{{Text: before, Style: a.inkFor(before)}, {Text: core, Style: s}, {Text: after, Style: a.inkFor(after)}}
	}
	return tui.Line{{Text: word, Style: a.inkFor(word)}}
}

// inkFor draws frames and arrows quieter than words.
func (a *App) inkFor(s string) tui.Style {
	for _, r := range s {
		if !(r >= 0x2500 && r <= 0x259f || strings.ContainsRune("←→↑↓↔▶◀▲▼-|+/\\·", r)) {
			return tui.FG(a.th.Text)
		}
	}
	return tui.FG(a.th.Dim)
}

// speech draws the small robot with a line of text beside it, in three rows.
func (a *App) speech(c *tui.Canvas, mood art.Mood, text string) {
	art.SmallRobot(c.Sub(0, 0, 7, 3), a.th, mood, a.scene())
	rows := (tui.Line(a.inline(text, tui.FG(a.th.Text)))).Wrap(c.W()-10, 0)
	y := 0
	if len(rows) == 1 {
		y = 1
	}
	for i, r := range rows {
		if i == 3 {
			break
		}
		c.PutLine(9, y+i, r)
	}
}

// banner writes a few words as big as possible in the middle of a row. Plain
// mode has no half blocks to build big letters from, so it spaces small ones.
func (a *App) banner(c *tui.Canvas, y int, text string, t float64, stops ...tui.Color) {
	if !a.St.Settings.PlainASCII {
		art.Letters(c, max((c.W()-art.LetterW(text))/2, 0), y, text, t, stops...)
		return
	}
	w := 4*len(text) - 3
	x := max((c.W()-w)/2, 0)
	for i, r := range text {
		c.Draw(x+4*i, y+1, string(r), tui.FG(tui.Gradient(float64(4*i)/float64(w), stops...)).With(tui.Bold))
	}
	c.Draw(x, y+2, strings.Repeat("=", w), tui.FG(a.th.Faint))
}
