package tui

import (
	"fmt"
	"html"
	"strings"
)

// HTML renders the grid as a web page with cells of 10 by 20 pixels, for
// screenshots.
func (c *Canvas) HTML(ascii bool) string {
	var b strings.Builder
	css := func(col Color, fallback string) string {
		if col == 0 {
			return fallback
		}
		return fmt.Sprintf("#%06x", uint32(col&0xffffff))
	}
	fmt.Fprintf(&b, `<!doctype html><meta charset="utf-8"><style>body{margin:0;background:#000;width:%dpx;height:%dpx;position:relative}
i{position:absolute;font:16.6px/20px Menlo,"STIX Two Math","Apple Symbols",monospace;width:10px;height:20px;overflow:hidden;white-space:pre}</style>`, 10*c.g.w, 20*c.g.h)
	for y := range c.g.h {
		for x := range c.g.w {
			d := &c.g.cells[y*c.g.w+x]
			if d.text == "" {
				continue
			}
			glyph, s := d.text, d.style
			if ascii {
				glyph, s = plainCell(glyph, s)
			}
			fg, bg, text := css(s.FG, "#ddd"), css(s.BG, "#000"), glyph
			switch text { // draw blocks as shapes: fonts leave hairline gaps
			case "▀":
				bg, text = "linear-gradient("+fg+" 50%,"+bg+" 50%)", " "
			case "▄":
				bg, text = "linear-gradient("+bg+" 50%,"+fg+" 50%)", " "
			case "█":
				bg, text = fg, " "
			}
			fmt.Fprintf(&b, `<i style="left:%dpx;top:%dpx;color:%s;background:%s`, 10*x, 20*y, fg, bg)
			if s.Attr&Bold != 0 {
				b.WriteString(";font-weight:bold")
			}
			if s.Attr&Italic != 0 {
				b.WriteString(";font-style:italic")
			}
			if s.Attr&(Underline|Curly) != 0 {
				b.WriteString(";text-decoration:underline " + css(s.Line, ""))
				if s.Attr&Curly != 0 {
					b.WriteString(" wavy")
				}
			}
			b.WriteString(`">` + html.EscapeString(text) + `</i>`)
		}
	}
	return b.String()
}
