package tui

import (
	"fmt"
	"strings"
)

// Frame draws a border and returns the window inside it.
func (c *Canvas) Frame(title string, border, label Style) *Canvas {
	return c.frame(title, border, label, [6]string{"╭", "╮", "╰", "╯", "─", "│"})
}

// DoubleFrame is Frame with a heavier border, for bosses and celebrations.
func (c *Canvas) DoubleFrame(title string, border, label Style) *Canvas {
	return c.frame(title, border, label, [6]string{"╔", "╗", "╚", "╝", "═", "║"})
}

func (c *Canvas) frame(title string, border, label Style, g [6]string) *Canvas {
	if c.w < 2 || c.h < 2 {
		return c.Sub(0, 0, 0, 0)
	}
	line := strings.Repeat(g[4], c.w-2)
	c.Draw(0, 0, g[0]+line+g[1], border)
	c.Draw(0, c.h-1, g[2]+line+g[3], border)
	for y := 1; y < c.h-1; y++ {
		c.Draw(0, y, g[5], border)
		c.Draw(c.w-1, y, g[5], border)
	}
	if title != "" && c.w > 6 {
		c.Draw(2, 0, " "+Fit(title, c.w-6)+" ", label)
	}
	return c.Inset(1, 1)
}

// Bar draws a progress bar with a colour gradient, precise to an eighth of a
// cell.
func (c *Canvas) Bar(x, y, w int, part float64, empty Color, stops ...Color) {
	part = min(max(part, 0), 1)
	eighths := int(part*float64(w*8) + 0.5)
	if part > 0 && eighths == 0 {
		eighths = 1
	}
	for i := range w {
		col := Gradient(float64(i)/float64(max(w-1, 1)), stops...)
		switch n := eighths - 8*i; {
		case n >= 8:
			c.Draw(x+i, y, "█", Style{FG: col, BG: empty})
		case n > 0:
			c.Draw(x+i, y, string([]rune("▏▎▍▌▋▊▉")[n-1]), Style{FG: col, BG: empty})
		default:
			c.Draw(x+i, y, " ", Style{BG: empty})
		}
	}
}

// Stars writes a one to three star rating.
func (c *Canvas) Stars(x, y, n int, on, off Style) int {
	x = c.Draw(x, y, strings.Repeat("★", n), on)
	return c.Draw(x, y, strings.Repeat("☆", 3-n), off)
}

// Scrollbar shows which part of a long text is visible.
func (c *Canvas) Scrollbar(x, y, h, top, total int, thumb, track Style) {
	if total <= h || h <= 0 {
		return
	}
	size := max(h*h/total, 1)
	pos := 0
	if total > h {
		pos = (top*(h-size) + (total-h)/2) / (total - h)
	}
	for i := range h {
		if i >= pos && i < pos+size {
			c.Draw(x, y+i, "┃", thumb)
		} else {
			c.Draw(x, y+i, "│", track)
		}
	}
}

// ID makes a mouse area name such as "unit:3".
func ID(kind string, n int) string { return fmt.Sprintf("%s:%d", kind, n) }

// ParseID splits a name made by ID.
func ParseID(id string) (kind string, n int) {
	kind, rest, ok := strings.Cut(id, ":")
	if ok {
		_, _ = fmt.Sscanf(rest, "%d", &n)
	}
	return kind, n
}
