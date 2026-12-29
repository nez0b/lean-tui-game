// Package editor is a small code editor for Lean: a text buffer with undo,
// selection, colouring, error marks and \to style symbol input.
package editor

import (
	"slices"
	"strings"
	"unicode"

	"leanvoyage/internal/tui"
)

// Pos is a zero-based place in the text. Col counts characters.
type Pos struct{ Line, Col int }

func (p Pos) before(q Pos) bool { return p.Line < q.Line || p.Line == q.Line && p.Col < q.Col }

type snapshot struct {
	lines [][]rune
	cur   Pos
}

// Editor holds one text. Rows are never changed in place, so snapshots for undo
// can share them.
type Editor struct {
	lines  [][]rune
	cur    Pos
	anchor *Pos // the other end of the selection
	column int  // where up and down try to stay, in screen columns; -1 unset

	undo, redo []snapshot
	typing     bool // the next letter joins the previous undo step

	abbreviation *Pos // where the backslash of an unfinished abbreviation is
	replaced     bool // the last key completed an abbreviation by itself

	version int
	tokens  [][]Token
	tokensV int

	top      int // first visible row
	width    int // of the text area when last drawn
	height   int
	follow   bool // scroll to the cursor at the next draw
	Marks    []Mark
	Clip     string // text cut or copied last
	LineBase int    // number shown for the first line
}

// New makes an editor.
func New(text string) *Editor {
	e := &Editor{width: 80, height: 24, column: -1, tokensV: -1, LineBase: 1, follow: true}
	e.lines = split(text)
	return e
}

func split(text string) [][]rune {
	var out [][]rune
	for _, l := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		out = append(out, []rune(l))
	}
	return out
}

// Text is the whole content.
func (e *Editor) Text() string {
	var b strings.Builder
	for i, l := range e.lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		b.WriteString(string(l))
	}
	return b.String()
}

// Version changes with every edit.
func (e *Editor) Version() int { return e.version }

// Cursor is where the next letter goes.
func (e *Editor) Cursor() Pos { return e.cur }

// Lines counts the lines.
func (e *Editor) Lines() int { return len(e.lines) }

// Line returns one line.
func (e *Editor) Line(n int) string {
	if n < 0 || n >= len(e.lines) {
		return ""
	}
	return string(e.lines[n])
}

func (e *Editor) clamp(p Pos) Pos {
	p.Line = min(max(p.Line, 0), len(e.lines)-1)
	p.Col = min(max(p.Col, 0), len(e.lines[p.Line]))
	return p
}

// SetCursor moves the cursor and drops the selection.
func (e *Editor) SetCursor(p Pos) { e.finish(); e.move(p, false) }

func (e *Editor) move(p Pos, extend bool) {
	if extend && e.anchor == nil {
		a := e.cur
		e.anchor = &a
	} else if !extend {
		e.anchor = nil
	}
	e.cur = e.clamp(p)
	e.typing, e.column, e.follow = false, -1, true
}

// Replace puts in a new text, as one step that can be undone.
func (e *Editor) Replace(text string) {
	if text == e.Text() {
		return
	}
	e.abbreviation = nil
	e.remember(false)
	e.lines = split(text)
	e.anchor = nil
	e.cur = e.clamp(e.cur)
	e.changed()
}

func (e *Editor) changed() { e.version++; e.column, e.follow = -1, true }

// remember stores the state before an edit. Letters typed in a row become one
// step.
func (e *Editor) remember(typing bool) {
	if !(typing && e.typing) {
		e.undo = append(e.undo, snapshot{slices.Clone(e.lines), e.cur})
		if len(e.undo) > 1000 {
			e.undo = e.undo[1:]
		}
	}
	e.typing = typing
	e.redo = nil
}

// Undo takes back the last step and reports whether there was one.
func (e *Editor) Undo() bool { return e.travel(&e.undo, &e.redo) }

// Redo repeats what Undo took back.
func (e *Editor) Redo() bool { return e.travel(&e.redo, &e.undo) }

func (e *Editor) travel(from, to *[]snapshot) bool {
	e.abbreviation, e.anchor, e.typing = nil, nil, false
	n := len(*from)
	if n == 0 {
		return false
	}
	*to = append(*to, snapshot{slices.Clone(e.lines), e.cur})
	s := (*from)[n-1]
	*from = (*from)[:n-1]
	e.lines, e.cur = slices.Clone(s.lines), s.cur
	e.changed()
	return true
}

// Selection returns the marked range in order.
func (e *Editor) Selection() (from, to Pos, ok bool) {
	if e.anchor == nil || *e.anchor == e.cur {
		return e.cur, e.cur, false
	}
	if e.anchor.before(e.cur) {
		return *e.anchor, e.cur, true
	}
	return e.cur, *e.anchor, true
}

func (e *Editor) slice(from, to Pos) string {
	if from.Line == to.Line {
		return string(e.lines[from.Line][from.Col:to.Col])
	}
	var b strings.Builder
	b.WriteString(string(e.lines[from.Line][from.Col:]))
	for i := from.Line + 1; i < to.Line; i++ {
		b.WriteString("\n" + string(e.lines[i]))
	}
	b.WriteString("\n" + string(e.lines[to.Line][:to.Col]))
	return b.String()
}

// Selected is the marked text.
func (e *Editor) Selected() string {
	from, to, _ := e.Selection()
	return e.slice(from, to)
}

// change swaps a range for a text and puts the cursor behind it. It does not
// touch the undo history.
func (e *Editor) change(from, to Pos, text string) {
	add := split(text)
	head, tail := e.lines[from.Line][:from.Col], e.lines[to.Line][to.Col:]
	last := len(add) - 1
	end := Pos{from.Line + last, len(add[last])}
	if last == 0 {
		end.Col += from.Col
	}
	rows := make([][]rune, 0, last+1)
	for i, l := range add {
		var row []rune
		if i == 0 {
			row = append(row, head...)
		}
		row = append(row, l...)
		if i == last {
			row = append(row, tail...)
		}
		rows = append(rows, row)
	}
	e.lines = slices.Concat(e.lines[:from.Line], rows, e.lines[to.Line+1:])
	e.cur, e.anchor = end, nil
	e.changed()
}

// Insert types a text over the selection, as one undo step.
func (e *Editor) Insert(text string) {
	e.finish()
	from, to, _ := e.Selection()
	e.remember(false)
	e.change(from, to, strings.ReplaceAll(text, "\t", "  "))
}

// typeRune handles one typed letter, abbreviations included.
func (e *Editor) typeRune(r rune) {
	from, to, marked := e.Selection()
	if marked {
		e.abbreviation = nil
	}
	t := load()
	if e.abbreviation != nil {
		so := string(e.lines[e.cur.Line][e.abbreviation.Col+1 : e.cur.Col])
		switch {
		case so == "" && r == '\\': // two backslashes write one
			e.abbreviation = nil
			return
		case len(t.with(so+string(r))) == 0:
			e.finish()
			from, to = e.cur, e.cur
		}
	}
	e.remember(!unicode.IsSpace(r) && !marked)
	if r == '\\' && e.abbreviation == nil {
		p := from
		e.abbreviation = &p
	}
	e.change(from, to, string(r))
	if e.abbreviation != nil {
		so := string(e.lines[e.cur.Line][e.abbreviation.Col+1 : e.cur.Col])
		if k := t.with(so); so != "" && len(k) == 1 && k[0] == so {
			e.finish() // nothing longer is possible
			e.replaced = true
		}
	}
}

// finish turns an unfinished abbreviation into its symbol.
func (e *Editor) finish() {
	if e.abbreviation == nil {
		return
	}
	at := *e.abbreviation
	e.abbreviation = nil
	if at.Line != e.cur.Line || e.cur.Col <= at.Col+1 {
		return
	}
	symbol, ok := load().expand(string(e.lines[at.Line][at.Col+1 : e.cur.Col]))
	if !ok {
		return
	}
	e.remember(true)
	before, after, _ := strings.Cut(symbol, cursorMark)
	e.change(at, e.cur, before+after)
	e.cur.Col -= len([]rune(after))
}

// Abbreviation returns the unfinished abbreviation, if there is one, and what
// it could become, best first.
func (e *Editor) Abbreviation(limit int) (typed string, options []Suggestion) {
	if e.abbreviation == nil || e.abbreviation.Line != e.cur.Line || e.cur.Col <= e.abbreviation.Col {
		return "", nil
	}
	t := load()
	so := string(e.lines[e.cur.Line][e.abbreviation.Col+1 : e.cur.Col])
	keys := slices.Clone(t.with(so))
	taught := func(k string) bool { return t.typed[t.symbols[k]] == k && handy[t.symbols[k]] == k }
	slices.SortStableFunc(keys, func(a, b string) int {
		if x, y := a == so, b == so; x != y {
			if x {
				return -1
			}
			return 1
		}
		if x, y := taught(a), taught(b); x != y {
			if x {
				return -1
			}
			return 1
		}
		return len(a) - len(b)
	})
	seen := map[string]bool{}
	for _, k := range keys {
		s := strings.ReplaceAll(t.symbols[k], cursorMark, "")
		if seen[s] {
			continue
		}
		seen[s] = true
		if options = append(options, Suggestion{`\` + k, s}); len(options) == limit {
			break
		}
	}
	return `\` + so, options
}

func wordRune(r rune) bool { return identPart(r) }

func (e *Editor) wordLeft(p Pos) Pos {
	if p.Col == 0 {
		if p.Line == 0 {
			return p
		}
		return Pos{p.Line - 1, len(e.lines[p.Line-1])}
	}
	l := e.lines[p.Line]
	i := p.Col
	for i > 0 && unicode.IsSpace(l[i-1]) {
		i--
	}
	if i > 0 {
		w := wordRune(l[i-1])
		for i > 0 && !unicode.IsSpace(l[i-1]) && wordRune(l[i-1]) == w {
			i--
		}
	}
	return Pos{p.Line, i}
}

func (e *Editor) wordRight(p Pos) Pos {
	l := e.lines[p.Line]
	if p.Col == len(l) {
		if p.Line == len(e.lines)-1 {
			return p
		}
		return Pos{p.Line + 1, 0}
	}
	i := p.Col
	for i < len(l) && unicode.IsSpace(l[i]) {
		i++
	}
	if i < len(l) {
		w := wordRune(l[i])
		for i < len(l) && !unicode.IsSpace(l[i]) && wordRune(l[i]) == w {
			i++
		}
	}
	return Pos{p.Line, i}
}

func indentOf(l []rune) int {
	n := 0
	for n < len(l) && l[n] == ' ' {
		n++
	}
	return n
}

func (e *Editor) newline() {
	from, to, _ := e.Selection()
	head := e.lines[from.Line][:from.Col]
	indent := min(indentOf(head), len(head))
	text := strings.TrimSpace(string(head))
	if strings.HasPrefix(text, "· ") {
		indent += 2 // stay inside the bullet
	}
	for _, end := range []string{" by", ":=", "=>", " do", " where", " with"} {
		if strings.HasSuffix(text, end) {
			indent += 2
			break
		}
	}
	e.remember(false)
	e.change(from, to, "\n"+strings.Repeat(" ", indent))
}

// lineRange is the lines touched by the selection.
func (e *Editor) lineRange() (int, int) {
	from, to, ok := e.Selection()
	if ok && to.Col == 0 && to.Line > from.Line {
		return from.Line, to.Line - 1
	}
	return from.Line, to.Line
}

// eachLine rewrites the selected lines and keeps the selection on them.
func (e *Editor) eachLine(f func([]rune) []rune) {
	a, b := e.lineRange()
	e.remember(false)
	e.lines = slices.Clone(e.lines)
	shift := func(p *Pos, before, after int) { p.Col = max(p.Col+after-before, 0) }
	for i := a; i <= b; i++ {
		old := len(e.lines[i])
		e.lines[i] = f(e.lines[i])
		if e.cur.Line == i {
			shift(&e.cur, old, len(e.lines[i]))
		}
		if e.anchor != nil && e.anchor.Line == i {
			shift(e.anchor, old, len(e.lines[i]))
		}
	}
	e.cur = e.clamp(e.cur)
	if e.anchor != nil {
		*e.anchor = e.clamp(*e.anchor)
	}
	e.changed()
}

func (e *Editor) comment() {
	a, b := e.lineRange()
	all := true
	for i := a; i <= b; i++ {
		if t := strings.TrimSpace(string(e.lines[i])); t != "" && !strings.HasPrefix(t, "--") {
			all = false
		}
	}
	e.eachLine(func(l []rune) []rune {
		n := indentOf(l)
		if n == len(l) {
			return l
		}
		if all {
			rest := strings.TrimPrefix(strings.TrimPrefix(string(l[n:]), "--"), " ")
			return append(slices.Clone(l[:n]), []rune(rest)...)
		}
		return slices.Concat(l[:n], []rune("-- "), l[n:])
	})
}

func (e *Editor) moveLines(by int) {
	a, b := e.lineRange()
	if a+by < 0 || b+by >= len(e.lines) {
		return
	}
	e.remember(false)
	block := slices.Clone(e.lines[a : b+1])
	rest := slices.Concat(e.lines[:a], e.lines[b+1:])
	e.lines = slices.Insert(rest, a+by, block...)
	e.cur = e.clamp(Pos{e.cur.Line + by, e.cur.Col})
	if e.anchor != nil {
		*e.anchor = e.clamp(Pos{e.anchor.Line + by, e.anchor.Col})
	}
	e.changed()
}

// Key handles a key press and reports whether it meant something. name is the
// key's name, such as "ctrl+z"; text is what it types.
func (e *Editor) Key(name, text string) bool {
	replaced := e.replaced
	e.replaced = false
	if name == "tab" && replaced {
		return true // it was meant to finish the symbol, which is done
	}
	if text != "" {
		for _, r := range text {
			e.typeRune(r)
		}
		return true
	}
	if e.abbreviation != nil {
		switch name {
		case "tab", "enter":
			e.finish()
			return true
		case "esc":
			e.abbreviation = nil
			return true
		case "backspace":
			if e.cur.Col <= e.abbreviation.Col+1 {
				e.abbreviation = nil
			}
		default:
			e.finish()
		}
	}
	base, extend := strings.CutPrefix(name, "shift+")
	if !extend {
		for _, m := range []string{"ctrl+", "alt+"} {
			if rest, ok := strings.CutPrefix(name, m+"shift+"); ok {
				base, extend = m+rest, true
			}
		}
	}
	from, to, marked := e.Selection()
	del := func(a, b Pos) {
		if a != b {
			e.remember(false)
			e.change(a, b, "")
		}
	}
	switch base {
	case "left":
		switch {
		case marked && !extend:
			e.move(from, false)
		case e.cur.Col > 0:
			e.move(Pos{e.cur.Line, e.cur.Col - 1}, extend)
		case e.cur.Line > 0:
			e.move(Pos{e.cur.Line - 1, len(e.lines[e.cur.Line-1])}, extend)
		default:
			e.move(e.cur, extend)
		}
	case "right":
		switch {
		case marked && !extend:
			e.move(to, false)
		case e.cur.Col < len(e.lines[e.cur.Line]):
			e.move(Pos{e.cur.Line, e.cur.Col + 1}, extend)
		case e.cur.Line < len(e.lines)-1:
			e.move(Pos{e.cur.Line + 1, 0}, extend)
		default:
			e.move(e.cur, extend)
		}
	case "up":
		e.vertical(-1, extend)
	case "down":
		e.vertical(1, extend)
	case "pgup":
		e.vertical(-max(e.height-2, 1), extend)
	case "pgdown":
		e.vertical(max(e.height-2, 1), extend)
	case "home", "ctrl+a":
		n := indentOf(e.lines[e.cur.Line])
		if e.cur.Col == n {
			n = 0
		}
		e.move(Pos{e.cur.Line, n}, extend)
	case "end":
		e.move(Pos{e.cur.Line, len(e.lines[e.cur.Line])}, extend)
	case "ctrl+home":
		e.move(Pos{}, extend)
	case "ctrl+end":
		e.move(Pos{len(e.lines) - 1, len(e.lines[len(e.lines)-1])}, extend)
	case "ctrl+left", "alt+left", "alt+b":
		e.move(e.wordLeft(e.cur), extend)
	case "ctrl+right", "alt+right", "alt+f":
		e.move(e.wordRight(e.cur), extend)
	case "alt+up":
		e.moveLines(-1)
	case "alt+down":
		e.moveLines(1)
	case "enter":
		e.newline()
	case "backspace":
		if marked {
			del(from, to)
			break
		}
		p := e.cur
		switch head := e.lines[p.Line][:p.Col]; {
		case p.Col > 0 && indentOf(head) == p.Col:
			p.Col = (p.Col - 1) / 2 * 2 // back to the previous indentation step
		case p.Col > 0:
			p.Col--
		case p.Line > 0:
			p = Pos{p.Line - 1, len(e.lines[p.Line-1])}
		}
		if p != e.cur {
			e.remember(true)
			e.change(p, e.cur, "")
		}
	case "delete", "ctrl+d":
		switch {
		case marked:
			del(from, to)
		case e.cur.Col < len(e.lines[e.cur.Line]):
			del(e.cur, Pos{e.cur.Line, e.cur.Col + 1})
		case e.cur.Line < len(e.lines)-1:
			del(e.cur, Pos{e.cur.Line + 1, 0})
		}
	case "alt+backspace", "ctrl+backspace", "ctrl+w":
		if marked {
			del(from, to)
		} else {
			del(e.wordLeft(e.cur), e.cur)
		}
	case "alt+delete", "ctrl+delete", "alt+d":
		del(e.cur, e.wordRight(e.cur))
	case "ctrl+k":
		if end := len(e.lines[e.cur.Line]); e.cur.Col < end {
			del(e.cur, Pos{e.cur.Line, end})
		} else if e.cur.Line < len(e.lines)-1 {
			del(e.cur, Pos{e.cur.Line + 1, 0})
		}
	case "ctrl+u":
		del(Pos{e.cur.Line, 0}, e.cur)
	case "tab":
		if extend { // shift+tab
			e.eachLine(func(l []rune) []rune { return l[min(indentOf(l), 2):] })
		} else if a, b := e.lineRange(); marked && a != b {
			e.eachLine(func(l []rune) []rune {
				if len(l) == 0 {
					return l
				}
				return append([]rune("  "), l...)
			})
		} else {
			e.remember(false)
			e.change(from, to, strings.Repeat(" ", 2-from.Col%2))
		}
	case "ctrl+z":
		if extend {
			e.Redo()
		} else {
			e.Undo()
		}
	case "ctrl+y":
		e.Redo()
	case "ctrl+/", "ctrl+_":
		e.comment()
	case "ctrl+c":
		if !marked {
			return false
		}
		e.Clip = e.Selected()
	case "ctrl+x":
		if !marked {
			return false
		}
		e.Clip = e.Selected()
		del(from, to)
	case "ctrl+v":
		if e.Clip == "" {
			return false
		}
		e.Insert(e.Clip)
	default:
		return false
	}
	return true
}

// SelectAll marks everything.
func (e *Editor) SelectAll() {
	e.finish()
	e.anchor = &Pos{}
	e.cur = Pos{len(e.lines) - 1, len(e.lines[len(e.lines)-1])}
}

// SelectWord marks the word at a place.
func (e *Editor) SelectWord(p Pos) {
	p = e.clamp(p)
	l := e.lines[p.Line]
	a, b := p.Col, p.Col
	for a > 0 && wordRune(l[a-1]) {
		a--
	}
	for b < len(l) && wordRune(l[b]) {
		b++
	}
	e.SetCursor(Pos{p.Line, a})
	e.move(Pos{p.Line, b}, true)
}

// row is one screen row: a stretch of a line.
type row struct {
	line, from, to int
	indent         int // of a continued line
}

func runeWidth(r rune) int {
	if r < 0x7f {
		return 1
	}
	return tui.Width(string(r))
}

// layout breaks long lines at spaces to fit the width.
func (e *Editor) layout() []row {
	var out []row
	w := max(e.width, 10)
	for n, l := range e.lines {
		from, indent := 0, 0
		for {
			used, i, space := indent, from, -1
			for i < len(l) && used+runeWidth(l[i]) <= w-1 { // one column stays free for the cursor
				used += runeWidth(l[i])
				if l[i] == ' ' && i > from {
					space = i + 1
				}
				i++
			}
			if i == len(l) {
				out = append(out, row{n, from, i, indent})
				break
			}
			if space > from && (from > 0 || space > indentOf(l)) {
				i = space
			}
			if i == from {
				i++ // never stand still
			}
			out = append(out, row{n, from, i, indent})
			from = i
			indent = min(indentOf(l)+4, w/2)
		}
	}
	return out
}

// place finds the row and screen column of a position.
func (e *Editor) place(rows []row, p Pos) (int, int) {
	for i, r := range rows {
		last := i+1 == len(rows) || rows[i+1].line != r.line
		if r.line == p.Line && p.Col >= r.from && (p.Col < r.to || last) {
			x := r.indent
			for _, c := range e.lines[r.line][r.from:p.Col] {
				x += runeWidth(c)
			}
			return i, x
		}
	}
	return 0, 0
}

// posAt finds the position nearest to a screen column in a row.
func (e *Editor) posAt(rows []row, i, x int) Pos {
	i = min(max(i, 0), len(rows)-1)
	r := rows[i]
	at := r.indent
	col := r.from
	for col < r.to && at+runeWidth(e.lines[r.line][col]) <= x {
		at += runeWidth(e.lines[r.line][col])
		col++
	}
	if col == r.to && col > r.from && i+1 < len(rows) && rows[i+1].line == r.line {
		col-- // the end of a broken row belongs to the next one
	}
	return Pos{r.line, col}
}

func (e *Editor) vertical(by int, extend bool) {
	rows := e.layout()
	i, x := e.place(rows, e.cur)
	if e.column >= 0 {
		x = e.column
	}
	switch to := i + by; {
	case to < 0 && i == 0:
		e.move(Pos{}, extend)
	case to >= len(rows) && i == len(rows)-1:
		e.move(Pos{len(e.lines) - 1, len(e.lines[len(e.lines)-1])}, extend)
	default:
		e.move(e.posAt(rows, to, x), extend)
	}
	e.column = x
}
