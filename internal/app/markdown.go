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
		for _, l := range editor.Colored(th, strings.Join(lines, "\n")) {
			for i := range l {
				if l[i].Style.BG == 0 {
					l[i].Style.BG = ground
				}
			}
			for i, r := range l.Wrap(w-4, 2) {
				edge := "▎ "
				if i > 0 {
					edge = "▎ "
				}
				out = append(out, append(tui.Line{{Text: edge, Style: tui.Style{FG: th.Accent3, BG: ground}}}, r...))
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
