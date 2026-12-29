package editor

import (
	"math/rand/v2"
	"strings"
	"testing"

	"leanvoyage/internal/art"
	"leanvoyage/internal/tui"
)

// at makes an editor from text with "|" where the cursor is.
func at(text string) *Editor {
	before, after, _ := strings.Cut(text, "|")
	e := New(before + after)
	l := strings.Split(before, "\n")
	e.cur = Pos{len(l) - 1, len([]rune(l[len(l)-1]))}
	return e
}

func show(e *Editor) string {
	l := strings.Split(e.Text(), "\n")
	r := []rune(l[e.cur.Line])
	l[e.cur.Line] = string(r[:e.cur.Col]) + "|" + string(r[e.cur.Col:])
	return strings.Join(l, "\n")
}

// press feeds keys: names in <>, everything else typed letter by letter.
func press(e *Editor, keys string) {
	for keys != "" {
		if keys[0] == '<' {
			if i := strings.IndexByte(keys, '>'); i > 0 {
				e.Key(keys[1:i], "")
				keys = keys[i+1:]
				continue
			}
		}
		r := []rune(keys)[0]
		e.Key(string(r), string(r))
		keys = keys[len(string(r)):]
	}
}

func TestKeys(t *testing.T) {
	for _, q := range []struct{ start, keys, want string }{
		{"ab|c", "x", "abx|c"},
		{"ab|c", "<backspace>", "a|c"},
		{"ab|c", "<delete>", "ab|"},
		{"ab\n|cd", "<backspace>", "ab|cd"},
		{"ab|\ncd", "<delete>", "ab|cd"},
		{"  foo bar|", "<alt+backspace>", "  foo |"},
		{"foo.bar baz|", "<ctrl+left><ctrl+left>", "foo.|bar baz"},
		{"|foo bar", "<alt+right><alt+right>", "foo bar|"},
		{"    x|", "<home>", "    |x"},
		{"    |x", "<home>", "|    x"},
		{"    |x", "<backspace>", "  |x"},
		{"   |x", "<backspace>", "  |x"},
		{"theorem t : p := by|", "<enter>", "theorem t : p := by\n  |"},
		{"  intro h|", "<enter>", "  intro h\n  |"},
		{"  · intro h|", "<enter>", "  · intro h\n    |"},
		{"  | zero =>|", "", ""},
		{"abc|", "<shift+left><shift+left>x", "ax|"},
		{"abc|", "<shift+left><ctrl+x><home><ctrl+v>", "c|ab"},
		{"a|b", "<tab>", "a |b"},
		{"  a|b", "<shift+tab>", "a|b"},
		{"a|\nb", "<shift+down><tab>", "  a\n  b|"},
		{"  foo|", "<ctrl+_>", "  -- foo|"},
		{"  -- foo|", "<ctrl+_>", "  foo|"},
		{"one\ntw|o", "<alt+up>", "tw|o\none"},
		{"one two|", "<ctrl+u>", "|"},
		{"|one", "<ctrl+k>", "|"},
		{"abc|", "d<ctrl+z>", "abc|"},
		{"|", "abc def<ctrl+z>", "abc |"},
		{"|", "abc def<ctrl+z><ctrl+z><ctrl+y>", "abc |"},
		{"lon|g\nx\nlong", "<down><down>", "long\nx\nlon|g"},
	} {
		if q.want == "" {
			continue
		}
		e := at(q.start)
		press(e, q.keys)
		if got := show(e); got != q.want {
			t.Errorf("%q then %s: %q, want %q", q.start, q.keys, got, q.want)
		}
	}
}

func TestAbbreviations(t *testing.T) {
	for keys, want := range map[string]string{
		`P \to Q`:              "P → Q|",
		`\forall x`:            "∀ x|",
		`\sum<tab>`:            "∑|",
		`\sum<tab><tab>`:       "∑ |",
		`\le5`:                 "≤5|",
		`\alpha<tab>`:          "α|",
		`h\_1<tab>`:            "h₁|",
		`\\`:                   `\|`,
		`\zzz`:                 "ζzz|",
		`\to<left>`:            "|→",
		`\to<backspace>`:       `\t|`,
		`\<backspace>a`:        "a|",
		`\to<esc> x`:           `\to x|`,
		`\R\to\R `:             "ℝ→ℝ |",
		`(\lam x, x)`:          "(λ x, x)|",
		`\to<tab><ctrl+z>`:     "|",
		`a \iff b \and c \or `: "a ↔ b ∧ c ∨ |",
	} {
		e := New("")
		press(e, keys)
		if got := show(e); got != want {
			t.Errorf("%s: %q, want %q", keys, got, want)
		}
	}
	// "<" would look like a key name in press.
	e := New("")
	for _, r := range `\<>` {
		e.Key(string(r), string(r))
	}
	e.Key("tab", "")
	if got := show(e); got != "⟨|⟩" {
		t.Errorf("brackets: %q", got)
	}
	e = New("")
	press(e, `\fora`)
	typed, options := e.Abbreviation(4)
	if typed != `\fora` || len(options) == 0 || options[0].Symbol != "∀" {
		t.Errorf("%q %v", typed, options)
	}
	for symbol, want := range map[string]string{"→": `\to`, "∀": `\all`, "⟨": `\<`, "ℝ": `\R`, "x": "", "∑": `\sum`, "‖": `\||`, "₁": `\1`, "²": `\^2`} {
		if got := HowToType(symbol); got != want {
			t.Errorf("%s is typed %q, want %q", symbol, got, want)
		}
	}
	for symbol := range handy { // every hint must really work
		how := HowToType(symbol)
		if how == "" {
			t.Errorf("no way to type %s", symbol)
			continue
		}
		e := New("")
		for _, r := range how {
			e.Key(string(r), string(r))
		}
		e.Key("tab", "")
		if e.Text() != symbol {
			t.Errorf("%s gives %q, want %q", how, e.Text(), symbol)
		}
	}
}

func TestHighlight(t *testing.T) {
	kinds := func(src string) string {
		lines := split(src)
		var b strings.Builder
		for n, toks := range Highlight(lines) {
			for _, k := range toks {
				b.WriteString(string("pkTtl-shnc"[map[Kind]int{Plain: 0, Keyword: 1, Tactic: 2, Type: 3, Literal: 4, Comment: 5, Symbol: 6, Hole: 7, Name: 8, Command: 9}[k.Kind]]))
				b.WriteString("[" + string(lines[n][k.From:k.To]) + "]")
			}
		}
		return b.String()
	}
	for src, want := range map[string]string{
		"theorem foo : Nat := by simp":        "k[theorem]n[foo]s[:]t[Nat]s[:=]k[by]T[simp]",
		"  intro h":                           "T[intro]",
		"  · exact h.symm":                    "s[·]T[exact]",
		"example : p := h.left":               "k[example]s[:]s[:=]",
		"x -- note":                           "-[-- note]",
		"/- a /- b -/ c -/ sorry":             "-[/-]-[ a /- b -/ c -/]h[sorry]",
		"/- a\nb -/ x":                        "-[/-]-[ a]-[b -/]",
		`"a -- b" 12`:                         `l["a -- b"]l[12]`,
		"#eval f 'x'":                         "c[#eval]l['x']",
		"@[simp] theorem h' : a = b := rfl":   "c[@[simp]k[theorem]n[h']s[:]s[=]s[:=]",
		"simp <;> ring":                       "T[simp]s[<;>]T[ring]",
		"have h : a ≤ b := by linarith [h.1]": "T[have]s[:]s[≤]s[:=]k[by]T[linarith]l[1]",
	} {
		if got := kinds(src); got != want {
			t.Errorf("%q\n got %s\nwant %s", src, got, want)
		}
	}
}

func TestRandomEditingKeepsItsPromises(t *testing.T) {
	keys := []string{"left", "right", "up", "down", "shift+left", "shift+right", "shift+up", "shift+down", "home", "end", "pgup", "pgdown", "ctrl+home", "ctrl+end",
		"ctrl+left", "ctrl+right", "enter", "backspace", "delete", "alt+backspace", "alt+delete", "ctrl+k", "ctrl+u", "tab", "shift+tab", "ctrl+z", "ctrl+y",
		"ctrl+_", "ctrl+c", "ctrl+x", "ctrl+v", "alt+up", "alt+down", "esc"}
	letters := []rune(`ab \\\to<>|∀→漢 (.`)
	th := &art.Themes[0]
	for seed := range uint64(150) {
		rng := rand.New(rand.NewPCG(seed, 7))
		start := "theorem t (a b : Nat) : a + b = b + a := by\n  sorry\n\n-- a rather long comment that has to be broken into several rows on the screen"
		e := New(start)
		w, h := 14+rng.IntN(60), 1+rng.IntN(12)
		for step := range 300 {
			if rng.IntN(2) == 0 {
				r := letters[rng.IntN(len(letters))]
				e.Key(string(r), string(r))
			} else {
				e.Key(keys[rng.IntN(len(keys))], "")
			}
			if e.cur != e.clamp(e.cur) || e.anchor != nil && *e.anchor != e.clamp(*e.anchor) {
				t.Fatalf("seed %d step %d: cursor %v or anchor %v outside the text", seed, step, e.cur, e.anchor)
			}
			c := tui.New(w, h)
			x, y, ok := e.Draw(c, th, true)
			if !ok || x < 0 || x >= w || y < 0 || y >= h {
				t.Fatalf("seed %d step %d: cursor drawn at %d,%d of %dx%d", seed, step, x, y, w, h)
			}
			if cx, cy := x, y; e.PosAt(cx, cy) != e.cur && e.cur.Col < len(e.lines[e.cur.Line]) {
				t.Fatalf("seed %d step %d: cursor %v is drawn where %v is", seed, step, e.cur, e.PosAt(cx, cy))
			}
		}
		// Rows put together give back the text.
		var b strings.Builder
		line := 0
		for _, r := range e.layout() {
			if r.line != line {
				b.WriteByte('\n')
				line = r.line
			}
			b.WriteString(string(e.lines[r.line][r.from:r.to]))
		}
		if b.String() != e.Text() {
			t.Fatalf("seed %d: rows lost text", seed)
		}
		press(e, "x") // so that nothing is left to redo
		e.finish()
		end := e.Text()
		n := 0
		for e.Undo() {
			n++
		}
		if e.Text() != start {
			t.Fatalf("seed %d: undoing everything gives %q", seed, e.Text())
		}
		for e.Redo() {
			n--
		}
		if n != 0 || e.Text() != end {
			t.Fatalf("seed %d: redoing everything differs", seed)
		}
	}
}

func TestReplaceCanBeUndone(t *testing.T) {
	e := at("abc|")
	e.Replace("x\ny")
	if e.cur != (Pos{0, 1}) || !e.Undo() || e.Text() != "abc" {
		t.Error(e.cur, e.Text())
	}
}
