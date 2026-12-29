// Package tui is the drawing layer: a grid of styled cells with clipping,
// overlapping regions and named areas for the mouse.
package tui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rivo/uniseg"
)

// Color is a 24-bit colour. The zero value means "leave as it is".
type Color uint32

const colorSet = 1 << 24

// Hex makes a colour from 0xRRGGBB.
func Hex(v uint32) Color { return Color(v&0xffffff | colorSet) }

func (c Color) parts() (r, g, b float64) {
	return float64(c >> 16 & 255), float64(c >> 8 & 255), float64(c & 255)
}

// Mix blends from a (t=0) to b (t=1).
func Mix(a, b Color, t float64) Color {
	if a == 0 {
		return b
	}
	if b == 0 {
		return a
	}
	t = min(max(t, 0), 1)
	r1, g1, b1 := a.parts()
	r2, g2, b2 := b.parts()
	at := func(x, y float64) uint32 { return uint32(x + (y-x)*t + 0.5) }
	return Hex(at(r1, r2)<<16 | at(g1, g2)<<8 | at(b1, b2))
}

// Gradient picks a colour along a list of stops, t from 0 to 1.
func Gradient(t float64, stops ...Color) Color {
	if len(stops) == 1 {
		return stops[0]
	}
	t = min(max(t, 0), 1) * float64(len(stops)-1)
	i := min(int(t), len(stops)-2)
	return Mix(stops[i], stops[i+1], t-float64(i))
}

// Luma is the perceived brightness, 0 to 1.
func (c Color) Luma() float64 {
	r, g, b := c.parts()
	return (0.2126*r + 0.7152*g + 0.0722*b) / 255
}

type Attr uint8

const (
	Bold Attr = 1 << iota
	Italic
	Underline
	Curly // a wavy underline where the terminal has one
	Strike
	Exact // code: plain mode must not swap its symbols
)

type Style struct {
	FG, BG Color
	Line   Color // underline colour
	Attr   Attr
}

// On returns the style on another background.
func (s Style) On(bg Color) Style { s.BG = bg; return s }

// With adds attributes.
func (s Style) With(a Attr) Style { s.Attr |= a; return s }

// FG is a style with only a text colour.
func FG(c Color) Style { return Style{FG: c} }

type cell struct {
	text  string // one visible character; "" is the right half of a wide one
	style Style
}

type grid struct {
	w, h  int
	cells []cell
	zones []Zone
	cut   []string
}

// Zone is a named area that reacts to the mouse.
type Zone struct {
	ID         string
	X, Y, W, H int
}

// Canvas is a window onto the grid. Coordinates start at its own corner, and
// nothing drawn can leave it.
type Canvas struct {
	g          *grid
	x, y, w, h int // where the window is on the grid
	cx, cy     int // clip rectangle on the grid
	cw, ch     int
}

// New makes an empty canvas.
func New(w, h int) *Canvas {
	w, h = max(w, 0), max(h, 0)
	g := &grid{w: w, h: h, cells: make([]cell, w*h)}
	for i := range g.cells {
		g.cells[i].text = " "
	}
	return &Canvas{g: g, w: w, h: h, cw: w, ch: h}
}

func (c *Canvas) W() int { return c.w }
func (c *Canvas) H() int { return c.h }

// Sub is a smaller window at x, y.
func (c *Canvas) Sub(x, y, w, h int) *Canvas {
	s := &Canvas{g: c.g, x: c.x + x, y: c.y + y, w: max(w, 0), h: max(h, 0)}
	x0, y0 := max(s.x, c.cx), max(s.y, c.cy)
	x1, y1 := min(s.x+s.w, c.cx+c.cw), min(s.y+s.h, c.cy+c.ch)
	s.cx, s.cy, s.cw, s.ch = x0, y0, max(x1-x0, 0), max(y1-y0, 0)
	return s
}

// Inset shrinks the window on every side.
func (c *Canvas) Inset(dx, dy int) *Canvas { return c.Sub(dx, dy, c.w-2*dx, c.h-2*dy) }

// Center is a window of the given size in the middle.
func (c *Canvas) Center(w, h int) *Canvas {
	w, h = min(w, c.w), min(h, c.h)
	return c.Sub((c.w-w)/2, (c.h-h)/2, w, h)
}

func (c *Canvas) at(x, y int) *cell {
	x, y = x+c.x, y+c.y
	if x < c.cx || y < c.cy || x >= c.cx+c.cw || y >= c.cy+c.ch {
		return nil
	}
	return &c.g.cells[y*c.g.w+x]
}

func (d *cell) paint(text string, s Style) {
	d.text = text
	if s.BG == 0 {
		s.BG = d.style.BG // text keeps the background it is written on
	}
	d.style = s
}

// Width counts the columns a text takes.
func Width(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return uniseg.StringWidth(s)
		}
		n++
	}
	return n
}

// Draw writes text and returns the column after it. Text that does not fit is
// cut without complaint; use Put for labels that must be readable.
func (c *Canvas) Draw(x, y int, text string, s Style) int {
	state := -1
	for len(text) > 0 {
		var g string
		var w int
		if text[0] < 0x80 && (len(text) == 1 || text[1] < 0x80) {
			g, text, w, state = text[:1], text[1:], 1, -1
		} else {
			g, text, w, state = uniseg.FirstGraphemeClusterInString(text, state)
		}
		if g == "\t" || g == "\n" || w == 0 {
			g, w = " ", 1
		}
		if d := c.at(x, y); d != nil {
			if w == 2 && c.at(x+1, y) == nil {
				d.paint(" ", s)
			} else {
				d.paint(g, s)
				if w == 2 {
					c.at(x+1, y).paint("", s)
				}
			}
		}
		x += w
	}
	return x
}

// Put writes a label. If it does not fit, it ends in "…" and the loss is
// recorded for Cut.
func (c *Canvas) Put(x, y int, text string, s Style) int {
	if room := c.w - x; Width(text) > room || y >= c.h {
		c.g.cut = append(c.g.cut, fmt.Sprintf("%q at %d,%d in a %dx%d window", text, x, y, c.w, c.h))
		text = Fit(text, room)
	}
	return c.Draw(x, y, text, s)
}

// PutFit writes text that may be shortened, such as a long title.
func (c *Canvas) PutFit(x, y, w int, text string, s Style) int {
	return c.Draw(x, y, Fit(text, min(w, c.w-x)), s)
}

// PutCenter writes a label in the middle of the line.
func (c *Canvas) PutCenter(y int, text string, s Style) {
	c.Put(max((c.w-Width(text))/2, 0), y, text, s)
}

// PutRight writes a label ending w columns from the right edge.
func (c *Canvas) PutRight(margin, y int, text string, s Style) {
	c.Put(c.w-margin-Width(text), y, text, s)
}

// Fit shortens text to w columns.
func Fit(text string, w int) string {
	if w <= 0 {
		return ""
	}
	if Width(text) <= w {
		return text
	}
	var b strings.Builder
	used, state := 0, -1
	for len(text) > 0 {
		var g string
		var gw int
		g, text, gw, state = uniseg.FirstGraphemeClusterInString(text, state)
		if used+gw > w-1 {
			break
		}
		b.WriteString(g)
		used += gw
	}
	return b.String() + "…"
}

// Fill clears the window with a background colour.
func (c *Canvas) Fill(bg Color) {
	for y := range c.h {
		for x := range c.w {
			if d := c.at(x, y); d != nil {
				*d = cell{" ", Style{BG: bg}}
			}
		}
	}
}

// Tint changes the background and keeps the text.
func (c *Canvas) Tint(bg Color) {
	for y := range c.h {
		for x := range c.w {
			if d := c.at(x, y); d != nil {
				d.style.BG = bg
			}
		}
	}
}

// Fade blends everything towards a colour, for the page behind a popup.
func (c *Canvas) Fade(to Color, t float64) {
	for y := range c.h {
		for x := range c.w {
			if d := c.at(x, y); d != nil {
				d.style.FG, d.style.BG, d.style.Line = Mix(d.style.FG, to, t), Mix(d.style.BG, to, t), 0
				d.style.Attr &^= Curly | Underline
			}
		}
	}
}

// Blank reports whether nothing is written at a cell.
func (c *Canvas) Blank(x, y int) bool {
	d := c.at(x, y)
	return d != nil && d.text == " "
}

// BG is the background at a cell.
func (c *Canvas) BG(x, y int) Color {
	if d := c.at(x, y); d != nil {
		return d.style.BG
	}
	return 0
}

// Mark names an area for the mouse. Later areas lie on top.
func (c *Canvas) Mark(id string, x, y, w, h int) {
	s := c.Sub(x, y, w, h)
	if s.cw > 0 && s.ch > 0 {
		c.g.zones = append(c.g.zones, Zone{id, s.cx, s.cy, s.cw, s.ch})
	}
}

// Block hides every area beneath the window, as a popup does.
func (c *Canvas) Block() { c.Mark("", 0, 0, c.w, c.h) }

// Zones lists the named areas.
func (c *Canvas) Zones() []Zone { return c.g.zones }

// Hit finds the area at a position and where in it the position lies.
func Hit(zones []Zone, x, y int) (id string, dx, dy int) {
	for i := len(zones) - 1; i >= 0; i-- {
		if z := zones[i]; x >= z.X && x < z.X+z.W && y >= z.Y && y < z.Y+z.H {
			return z.ID, x - z.X, y - z.Y
		}
	}
	return "", 0, 0
}

// Origin is the window's place on the whole screen.
func (c *Canvas) Origin() (x, y int) { return c.x, c.y }

// Cut lists labels that did not fit.
func (c *Canvas) Cut() []string { return c.g.cut }

// Plain is the text without colours, for tests.
func (c *Canvas) Plain() string {
	var b strings.Builder
	for y := range c.g.h {
		var line strings.Builder
		for x := range c.g.w {
			line.WriteString(c.g.cells[y*c.g.w+x].text)
		}
		b.WriteString(strings.TrimRight(line.String(), " "))
		b.WriteByte('\n')
	}
	return b.String()
}

// Render turns the grid into terminal output. ascii replaces frames and other
// drawing symbols by plain characters.
func (c *Canvas) Render(ascii bool) string {
	var b strings.Builder
	b.Grow(len(c.g.cells) * 6)
	for y := range c.g.h {
		if y > 0 {
			b.WriteByte('\n')
		}
		var now Style
		for x := range c.g.w {
			d := &c.g.cells[y*c.g.w+x]
			if d.text == "" {
				continue
			}
			text, style := d.text, d.style
			if ascii {
				text, style = plainCell(text, style)
			}
			if style != now {
				writeStyle(&b, style)
				now = style
			}
			b.WriteString(text)
		}
		b.WriteString("\x1b[m")
	}
	return b.String()
}

func writeStyle(b *strings.Builder, s Style) {
	b.WriteString("\x1b[0")
	if s.Attr&Bold != 0 {
		b.WriteString(";1")
	}
	if s.Attr&Italic != 0 {
		b.WriteString(";3")
	}
	if s.Attr&Curly != 0 {
		b.WriteString(";4:3")
	} else if s.Attr&Underline != 0 {
		b.WriteString(";4")
	}
	if s.Attr&Strike != 0 {
		b.WriteString(";9")
	}
	color := func(kind string, c Color) {
		if c != 0 {
			b.WriteString(kind)
			b.WriteString(strconv.Itoa(int(c >> 16 & 255)))
			b.WriteByte(';')
			b.WriteString(strconv.Itoa(int(c >> 8 & 255)))
			b.WriteByte(';')
			b.WriteString(strconv.Itoa(int(c & 255)))
		}
	}
	color(";38;2;", s.FG)
	color(";48;2;", s.BG)
	if s.Attr&(Curly|Underline) != 0 && s.Line != 0 {
		b.WriteString(";58:2::")
		b.WriteString(strconv.Itoa(int(s.Line >> 16 & 255)))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(int(s.Line >> 8 & 255)))
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(int(s.Line & 255)))
	}
	b.WriteByte('m')
}
