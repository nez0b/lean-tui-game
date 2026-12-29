package app

import (
	"strings"
	"testing"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

func plain(ls []tui.Line) string {
	var b strings.Builder
	for _, l := range ls {
		b.WriteString(strings.TrimRight(l.Text(), " ") + "\n")
	}
	return b.String()
}

func TestMarkdown(t *testing.T) {
	a := &App{th: art.ThemeByID("")}
	for _, c := range []struct{ name, src, want string }{
		{"paragraph", "one\ntwo\n\nthree", "one two\n\nthree\n"},
		{"list goes on", "- one\n  two\n- three", "• one two\n• three\n"},
		{"code in a list", "- one\n\n      x = y\n\n- two", "• one\n\n▎ x = y\n\n• two\n"},
		{"marked code over two lines", "- `f x :\n      a ≤ b` holds\n- two", "• f x : a ≤ b holds\n• two\n"},
		{"code in bold", "**`rfl` fails:** why", "rfl fails: why\n"},
		{"fence", "see\n```lean\nexact h\n```\nthen", "see\n\n▎ exact h\n\nthen\n"},
	} {
		if got := plain(a.markdown(c.src, 60)); got != c.want {
			t.Errorf("%s:\n%s\nwant:\n%s", c.name, got, c.want)
		}
	}
}

// Blocks wider than the pane keep their columns.
func TestFitBlock(t *testing.T) {
	a := &App{th: art.ThemeByID("")}
	for _, c := range []struct{ name, src, want string }{
		{"shared gaps shrink", "  ring          equations in rings\n  omega         linear facts",
			"▎ ring    equations in rings\n▎ omega   linear facts\n"},
		{"a cell wraps under its start", "  ring     equations that hold in rings\n  omega    linear facts",
			"▎ ring    equations that hold\n▎         in rings\n▎ omega   linear facts\n"},
		{"a cell without room goes below", "  let x ← safeDivide 10 2    -- x = 5\n  return x                   -- five",
			"▎ let x ← safeDivide 10 2\n▎   -- x = 5\n▎ return x\n▎   -- five\n"},
		{"what fits stays as it is", "  a        b\n     c", "▎ a        b\n▎    c\n"},
	} {
		if got := plain(a.markdown(c.src, 32)); got != c.want {
			t.Errorf("%s:\n%s\nwant:\n%s", c.name, got, c.want)
		}
	}
}

// Every lesson, guide and hint is laid out without leftover marks.
func TestLessonsReadWell(t *testing.T) {
	a := &App{th: art.ThemeByID("")}
	root, err := curriculum.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := curriculum.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	letters := func(ls []tui.Line) string { // all but blanks and drawn lines
		var b strings.Builder
		for _, l := range ls {
			for _, r := range strings.TrimPrefix(l.Text(), "▎") {
				if r != ' ' && r != '─' {
					b.WriteRune(r)
				}
			}
		}
		return b.String()
	}
	look := func(where, src string) {
		if !strings.Contains(src, "|--") && !strings.Contains(src, "| --") { // tables mix their cells when they wrap
			whole := letters(a.markdown(src, 500))
			for _, w := range []int{28, 32, 40} {
				narrow := a.markdown(src, w)
				if letters(narrow) != whole {
					t.Errorf("%s: at %d columns something is missing", where, w)
				}
				for _, l := range narrow {
					if l.Width() > w {
						t.Errorf("%s: too wide for %d: %s", where, w, l.Text())
					}
				}
			}
		}
		for _, l := range a.markdown(src, 60) {
			if s := l.Text(); !strings.HasPrefix(s, "▎") && strings.ContainsAny(s, "`") {
				t.Errorf("%s: %s", where, s)
			}
			if l.Width() > 60 {
				t.Errorf("%s: too wide: %s", where, l.Text())
			}
		}
	}
	for _, c := range cat.Courses {
		look(c.ID, c.Guide)
		for _, u := range c.Units {
			look(u.Key(), u.Guide)
			for _, m := range u.Missions {
				look(m.Key(), m.Lesson())
				look(m.Key()+" hint", m.Hint)
				look(m.Key()+" more", m.MoreHint)
			}
		}
	}
}

// Every error note fits the narrowest goal pane, and none shows its marks.
func TestErrorNotesFit(t *testing.T) {
	a := start(t, nil).a
	for _, n := range a.Lib.Errors {
		for _, l := range a.noteLines(&n, 28) {
			if text := l.Text(); tui.Width(text) > 28 || strings.Contains(text, "`") {
				t.Errorf("%s: %q", n.ID, text)
			}
		}
	}
}
