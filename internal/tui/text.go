package tui

import "strings"

// Span is a run of text in one style.
type Span struct {
	Text  string
	Style Style
}

// Line is one row of styled text.
type Line []Span

// Width counts the columns of a line.
func (l Line) Width() int {
	n := 0
	for _, s := range l {
		n += Width(s.Text)
	}
	return n
}

// Text drops the styles.
func (l Line) Text() string {
	var b strings.Builder
	for _, s := range l {
		b.WriteString(s.Text)
	}
	return b.String()
}

// PutLine draws a styled line, cutting it at the edge.
func (c *Canvas) PutLine(x, y int, l Line) int {
	for _, s := range l {
		x = c.Draw(x, y, s.Text, s.Style)
	}
	return x
}

// Wrap breaks a styled line at spaces so that no row is wider than w. Later
// rows start with indent spaces. A word that is too long is broken.
func (l Line) Wrap(w, indent int) []Line {
	w = max(w, 8)
	indent = min(indent, max(w/2, w-12))
	var rows []Line
	var row Line
	used := 0
	add := func(text string, s Style) {
		if n := len(row); n > 0 && row[n-1].Style == s {
			row[n-1].Text += text
		} else {
			row = append(row, Span{text, s})
		}
		used += Width(text)
	}
	flush := func() {
		if n := len(row); n > 0 {
			row[n-1].Text = strings.TrimRight(row[n-1].Text, " ")
		}
		rows = append(rows, row)
		row, used = nil, 0
		if indent > 0 {
			add(strings.Repeat(" ", indent), Style{})
		}
	}
	// A word may run across spans, as in "`x`,": gather it before placing it.
	var word Line
	wordW := 0
	place := func() {
		if wordW == 0 {
			return
		}
		if used+wordW > w && used > indent {
			flush()
		}
		for _, s := range word {
			for text := s.Text; text != ""; {
				if used >= w {
					flush()
				}
				part := text
				if Width(text) > w-used {
					part = cutAt(text, w-used)
					if part == "" {
						flush()
						continue
					}
				}
				add(part, s.Style)
				text = text[len(part):]
			}
		}
		word, wordW = nil, 0
	}
	for _, s := range l {
		for text := s.Text; text != ""; {
			if text[0] == ' ' {
				place()
				n := len(text) - len(strings.TrimLeft(text, " "))
				if used+n < w {
					add(text[:n], s.Style)
				} else {
					flush()
				}
				text = text[n:]
				continue
			}
			i := strings.IndexByte(text, ' ')
			if i < 0 {
				i = len(text)
			}
			word = append(word, Span{text[:i], s.Style})
			wordW += Width(text[:i])
			text = text[i:]
		}
	}
	place()
	if used > indent || len(rows) == 0 {
		rows = append(rows, row)
	}
	return rows
}

// cutAt returns the longest start of text that fits w columns.
func cutAt(text string, w int) string {
	n := 0
	for i, r := range text {
		if n += Width(string(r)); n > w {
			return text[:i]
		}
	}
	return text
}

// WrapText breaks plain text into rows.
func WrapText(text string, w int) []string {
	var out []string
	for _, para := range strings.Split(text, "\n") {
		for _, l := range (Line{{Text: para}}).Wrap(w, 0) {
			out = append(out, l.Text())
		}
	}
	return out
}
