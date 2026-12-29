package app

import (
	"regexp"
	"strings"

	"leanvoyage/internal/editor"
	"leanvoyage/internal/tui"
)

var (
	inlineMark = regexp.MustCompile("`[^`]+`|\\*\\*[^*]+\\*\\*|\\*[^\\s*](?:[^*]*[^\\s*])?\\*|\\[[^\\]]+\\]\\([^)]+\\)")
	listMark   = regexp.MustCompile(`^(\s*)([-*•]|\d+[.)])\s+(.*)$`)
	tableRule  = regexp.MustCompile(`^\|?[\s:|-]+\|?$`)
)

// inline styles `code`, **bold**, *italic* and links.
func (a *App) inline(text string, base tui.Style) []tui.Span {
	var out []tui.Span
	add := func(s string, st tui.Style) {
		if s != "" {
			out = append(out, tui.Span{Text: s, Style: st})
		}
	}
	for text != "" {
		m := inlineMark.FindStringIndex(text)
		if m == nil {
			break
		}
		add(text[:m[0]], base)
		w := text[m[0]:m[1]]
		switch {
		case w[0] == '`':
			add(strings.Trim(w, "`"), tui.FG(a.th.Accent).On(base.BG))
		case strings.HasPrefix(w, "**"):
			out = append(out, a.inline(w[2:len(w)-2], tui.FG(a.th.Bright).On(base.BG).With(tui.Bold))...)
		case w[0] == '*':
			add(w[1:len(w)-1], base.With(tui.Italic))
		default:
			label, _, _ := strings.Cut(w[1:], "](")
			add(label, tui.FG(a.th.Accent3).On(base.BG).With(tui.Underline))
		}
		text = text[m[1]:]
	}
	add(text, base)
	return out
}

// markdown lays out a lesson or guide for a width.
func (a *App) markdown(src string, w int) []tui.Line {
	th := a.th
	body := tui.FG(th.Text)
	var out []tui.Line
	blank := func() {
		if len(out) > 0 && len(out[len(out)-1]) > 0 {
			out = append(out, nil)
		}
	}
	var para []string
	flush := func() {
		if len(para) > 0 {
			out = append(out, tui.Line(a.inline(strings.Join(para, " "), body)).Wrap(w, 0)...)
			para = nil
		}
	}
	code := func(lines []string) {
		for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
			lines = lines[:len(lines)-1]
		}
		common := 99
		for _, l := range lines {
			if strings.TrimSpace(l) != "" {
				common = min(common, len(l)-len(strings.TrimLeft(l, " ")))
			}
		}
		for i, l := range lines {
			lines[i] = l[min(common, len(l)):]
		}
		ground := tui.Mix(th.Panel, th.Raised, 0.45)
		blank()
		rows, hangs := fitBlock(lines, w-3)
		for n, l := range editor.Colored(th, strings.Join(rows, "\n")) {
			for i := range l {
				if l[i].Style.BG == 0 {
					l[i].Style.BG = ground
				}
			}
			hang := 2
			if n < len(hangs) {
				hang = hangs[n]
			}
			for _, r := range l.Wrap(w-3, hang) {
				out = append(out, append(tui.Line{{Text: "▎ ", Style: tui.Style{FG: th.Accent3, BG: ground}}}, r...))
			}
		}
		out = append(out, nil)
	}
	lines := strings.Split(strings.ReplaceAll(src, "\t", "  "), "\n")
	listIndent := -1 // of the list item being read
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " ")
		text := strings.TrimLeft(line, " ")
		indent := len(line) - len(text)
		if text == "" {
			flush()
			blank()
			// A list goes on after a blank line only with more items or indented text.
			continue
		}
		if strings.HasPrefix(text, "```") {
			flush()
			var block []string
			for i++; i < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[i]), "```"); i++ {
				block = append(block, lines[i])
			}
			code(block)
			listIndent = -1
			continue
		}
		if level := len(text) - len(strings.TrimLeft(text, "#")); indent == 0 && level > 0 && level < 5 && strings.HasPrefix(text[level:], " ") {
			flush()
			blank()
			st := tui.FG(th.Accent).With(tui.Bold)
			if level == 1 {
				st = tui.FG(th.Accent2).With(tui.Bold)
			}
			for _, r := range tui.Line(a.inline(strings.TrimSpace(text[level:]), st)).Wrap(w, 0) {
				out = append(out, r)
			}
			if level == 1 {
				out = append(out, tui.Line{{Text: strings.Repeat("─", min(w, 32)), Style: tui.FG(th.Border)}})
			}
			listIndent = -1
			continue
		}
		if strings.HasPrefix(text, "|") && i+1 < len(lines) && tableRule.MatchString(strings.TrimSpace(lines[i+1])) {
			flush()
			var rows [][]string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
				if t := strings.TrimSpace(lines[i]); !tableRule.MatchString(t) {
					rows = append(rows, tableCells(t))
				}
			}
			i--
			blank()
			out = append(out, a.table(rows, w)...)
			out = append(out, nil)
			continue
		}
		if m := listMark.FindStringSubmatch(line); m != nil && !(len(m[1]) >= 4 && listIndent < 0) {
			flush()
			listIndent = len(m[1])
			item := m[3]
			hang := len(m[0]) - len(m[3])
			for i+1 < len(lines) { // continuation lines
				next := strings.TrimRight(lines[i+1], " ")
				t := strings.TrimLeft(next, " ")
				open := strings.Count(item, "`")%2 == 1 // `code` that goes on in the next line
				if t == "" || strings.HasPrefix(t, "```") || !open && (indentedLess(next, listIndent) || listMark.MatchString(next) || len(next)-len(t) >= hang+2) {
					break
				}
				item += " " + t
				i++
			}
			bullet := m[2]
			if strings.ContainsAny(bullet, "-*•") {
				bullet = "•"
			}
			lead := strings.Repeat(" ", min(listIndent, 6)) + bullet + " "
			l := append(tui.Line{{Text: lead, Style: tui.FG(th.Accent2)}}, a.inline(item, body)...)
			out = append(out, l.Wrap(w, tui.Width(lead))...)
			continue
		}
		if indent >= 2 && len(para) == 0 && !(listIndent >= 0 && indent <= listIndent+3) { // a block set off by indentation is code
			var block []string
			for ; i < len(lines); i++ {
				l := strings.TrimRight(lines[i], " ")
				t := strings.TrimLeft(l, " ")
				if t != "" && len(l)-len(t) < indent {
					break
				}
				block = append(block, l)
			}
			i--
			code(block)
			continue
		}
		if indent == 0 {
			listIndent = -1
		}
		para = append(para, text)
	}
	flush()
	for len(out) > 0 && len(out[len(out)-1]) == 0 {
		out = out[:len(out)-1]
	}
	return out
}

// fitBlock narrows a code block or a small picture to w columns without losing
// its columns. Gaps that all lines share shrink first. What is still too wide
// is laid out cell by cell: a cell wraps under its own start, and one without
// room moves to the next row. It returns the rows and, for each, the indent
// for the parts that Wrap breaks off.
func fitBlock(lines []string, w int) (rows []string, hangs []int) {
	const gap, room, step = 3, 12, 2 // spaces that part two cells; the least a cell can wrap in; plain indent
	widest := 0
	var text [][]rune
	for _, l := range lines {
		r := []rune(strings.TrimRight(l, " "))
		text = append(text, r)
		widest = max(widest, len(r))
	}
	if widest <= w {
		return lines, nil
	}
	empty := 0 // shared blank columns up to here
	for x := widest - 1; x >= 0; x-- {
		blank := true
		for _, r := range text {
			blank = blank && (x >= len(r) || r[x] == ' ')
		}
		if !blank {
			empty = 0
			continue
		}
		if empty++; empty > gap {
			for i, r := range text {
				if x < len(r) {
					text[i] = append(r[:x:x], r[x+1:]...)
				}
			}
		}
	}
	last := 4 // where the text above hangs
	for _, r := range text {
		if len(r) <= w {
			rows, hangs = append(rows, string(r)), append(hangs, step)
			continue
		}
		row, starts := "", []int{}
		put := func(at int, cell string) {
			row += strings.Repeat(" ", max(at-tui.Width(row), 0)) + cell
			starts = append(starts, at)
		}
		flush := func(hang int) {
			if row != "" {
				rows, hangs = append(rows, row), append(hangs, hang)
				row = ""
			}
		}
		for _, c := range cells(r, gap) {
			size := len([]rune(c.text))
			at := c.at
			if at+size > w && at > w-room { // no room there: below, under a cell that has some
				under := min(at, last)
				if len(starts) > 0 {
					flush(step)
					under = starts[0] + step
					for _, s := range starts[1:] {
						if s+size <= w || s <= w-room {
							under = s
						}
					}
				}
				at = under
			}
			if at < tui.Width(row) {
				flush(step)
			}
			put(at, c.text)
			if at+size > w {
				hang := at
				if len(starts) == 1 && (at == 0 || at != last) { // a line of its own, not one that goes on
					hang += step
				}
				last = at
				flush(hang)
			}
		}
		if len(starts) > 1 {
			last = starts[len(starts)-1]
		}
		flush(step)
	}
	return rows, hangs
}

type cell struct {
	at   int
	text string
}

// cells splits a line where at least gap spaces stand.
func cells(line []rune, gap int) []cell {
	var out []cell
	for i := 0; i < len(line); {
		if line[i] == ' ' {
			i++
			continue
		}
		end, blanks := i, 0
		for j := i; j < len(line) && blanks < gap; j++ {
			if line[j] == ' ' {
				blanks++
			} else {
				end, blanks = j+1, 0
			}
		}
		out = append(out, cell{i, string(line[i:end])})
		i = end
	}
	return out
}

func indentedLess(line string, listIndent int) bool {
	return len(line)-len(strings.TrimLeft(line, " ")) <= listIndent
}

func tableCells(row string) []string {
	row = strings.TrimSuffix(strings.TrimPrefix(row, "|"), "|")
	row = strings.ReplaceAll(row, `\|`, "\x00")
	cells := strings.Split(row, "|")
	for i := range cells {
		cells[i] = strings.TrimSpace(strings.ReplaceAll(cells[i], "\x00", "|"))
	}
	return cells
}

// table lays out rows in columns, wrapping cells that are too long.
func (a *App) table(rows [][]string, w int) []tui.Line {
	if len(rows) == 0 {
		return nil
	}
	n := len(rows[0])
	widths := make([]int, n)
	for _, r := range rows {
		for i := range min(n, len(r)) {
			widths[i] = max(widths[i], tui.Line(a.inline(r[i], tui.Style{})).Width())
		}
	}
	room := w - 3*(n-1)
	for total(widths) > room { // shrink the widest column first
		big := 0
		for i := range widths {
			if widths[i] > widths[big] {
				big = i
			}
		}
		if widths[big] <= 8 {
			break
		}
		widths[big]--
	}
	var out []tui.Line
	for ri, r := range rows {
		style := tui.FG(a.th.Text)
		if ri == 0 {
			style = tui.FG(a.th.Dim).With(tui.Bold)
		}
		var cells [][]tui.Line
		height := 1
		for i := range n {
			text := ""
			if i < len(r) {
				text = r[i]
			}
			c := tui.Line(a.inline(text, style)).Wrap(widths[i], 0)
			cells = append(cells, c)
			height = max(height, len(c))
		}
		for y := range height {
			var l tui.Line
			for i := range n {
				used := 0
				if y < len(cells[i]) {
					l = append(l, cells[i][y]...)
					used = cells[i][y].Width()
				}
				if i < n-1 {
					l = append(l, tui.Span{Text: strings.Repeat(" ", max(widths[i]-used, 0)) + " │ ", Style: tui.FG(a.th.Border)})
				}
			}
			out = append(out, l)
		}
		if ri == 0 {
			var l tui.Line
			for i := range n {
				if i > 0 {
					l = append(l, tui.Span{Text: "─┼─", Style: tui.FG(a.th.Border)})
				}
				l = append(l, tui.Span{Text: strings.Repeat("─", widths[i]), Style: tui.FG(a.th.Border)})
			}
			out = append(out, l)
		}
	}
	return out
}

func total(v []int) int {
	n := 0
	for _, x := range v {
		n += x
	}
	return n
}
