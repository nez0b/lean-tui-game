package tui

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestDrawingStaysInsideItsWindow(t *testing.T) {
	c := New(10, 3)
	c.Sub(2, 1, 4, 1).Draw(-1, 0, "abcdefgh", Style{})
	c.Sub(8, 2, 9, 9).Draw(0, 0, "xyz", Style{})
	c.Sub(2, 1, 4, 1).Draw(0, 1, "no", Style{})
	if got := c.Plain(); got != "\n  bcde\n        xy\n" {
		t.Errorf("%q", got)
	}
}

func TestWideCharactersNeverSplit(t *testing.T) {
	c := New(5, 1)
	c.Draw(0, 0, "a漢字b漢", Style{})
	if got := c.Plain(); got != "a漢字\n" {
		t.Errorf("%q", got)
	}
	c = New(4, 1)
	c.Draw(0, 0, "abc漢", Style{})
	if w := ansi.StringWidth(strings.TrimSuffix(c.Render(false), "\n")); w != 4 {
		t.Errorf("row is %d wide", w)
	}
}

func TestLostLabelsAreRecorded(t *testing.T) {
	c := New(6, 2)
	c.Put(0, 0, "short", Style{})
	if len(c.Cut()) != 0 {
		t.Fatal(c.Cut())
	}
	c.Put(2, 1, "too long", Style{})
	if len(c.Cut()) != 1 || c.Plain() != "short\n  too…\n" {
		t.Errorf("%v %q", c.Cut(), c.Plain())
	}
}

func TestZones(t *testing.T) {
	c := New(20, 10)
	c.Mark("under", 0, 0, 20, 10)
	p := c.Sub(5, 5, 6, 3)
	p.Block()
	p.Mark("button", 1, 1, 9, 1) // reaches past the popup, so it is clipped
	z := c.Zones()
	for _, q := range []struct {
		x, y int
		want string
	}{{0, 0, "under"}, {5, 5, ""}, {6, 6, "button"}, {10, 6, "button"}, {11, 6, "under"}} {
		if id, _, _ := Hit(z, q.x, q.y); id != q.want {
			t.Errorf("%d,%d: %q, want %q", q.x, q.y, id, q.want)
		}
	}
	if k, n := ParseID(ID("unit", 12)); k != "unit" || n != 12 {
		t.Error(k, n)
	}
}

func TestRenderedRowsAllHaveFullWidth(t *testing.T) {
	c := New(30, 5)
	f := c.Frame("∀ε>0, 𝒞", FG(Hex(0xff0000)), Style{}.With(Bold))
	f.Draw(0, 0, "⟨x, y⟩ → ‖z‖² ★", Style{Line: Hex(1), Attr: Curly})
	f.Bar(1, 2, 10, 0.33, Hex(0x222222), Hex(0x00ff00), Hex(0xff00ff))
	for _, ascii := range []bool{false, true} {
		for i, row := range strings.Split(c.Render(ascii), "\n") {
			if w := ansi.StringWidth(row); w != 30 {
				t.Errorf("ascii=%v row %d is %d wide", ascii, i, w)
			}
		}
	}
	out := ansi.Strip(c.Render(true))
	if strings.ContainsAny(out, "╭─│█★") || !strings.Contains(out, "⟨x, y⟩ → ‖z‖²") {
		t.Errorf("plain mode should change frames and keep Lean symbols:\n%s", out)
	}
}

func TestWrapKeepsEveryWordAndWidth(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	pieces := []string{"a", "of", "word", "∀ x, x ∈ s", "‖x - y‖^2", "antidisestablishmentarianism", " ", "  ", "`x`", ",", "漢字"}
	for range 3000 {
		var l Line
		for range rng.IntN(12) {
			l = append(l, Span{pieces[rng.IntN(len(pieces))], Style{FG: Hex(uint32(rng.IntN(3)))}})
		}
		w, indent := 8+rng.IntN(30), rng.IntN(5)
		rows := l.Wrap(w, indent)
		var all string
		for _, r := range rows {
			if r.Width() > w {
				t.Fatalf("row %q is wider than %d", r.Text(), w)
			}
			all += r.Text()
		}
		squash := func(s string) string { return strings.ReplaceAll(s, " ", "") }
		if squash(all) != squash(l.Text()) {
			t.Fatalf("lost text: %q became %q", l.Text(), all)
		}
	}
}

func TestMixAndGradient(t *testing.T) {
	a, b := Hex(0x000000), Hex(0xffffff)
	if Mix(a, b, 0) != a || Mix(a, b, 1) != b || Mix(a, b, 0.5) != Hex(0x808080) {
		t.Error("mix")
	}
	if Gradient(0, a, b) != a || Gradient(1, a, b, a) != a || Gradient(0.5, a, b, a) != b {
		t.Error("gradient")
	}
}

func TestPlainModeKeepsCode(t *testing.T) {
	c := New(12, 1)
	c.Draw(0, 0, "· x", FG(0xffffff).With(Exact))
	c.Draw(5, 0, "· ★", FG(0xffffff))
	c.Draw(9, 0, "▀", Style{FG: 0xff0000, BG: 0x0000ff})
	got := c.Render(true)
	for _, want := range []string{"· x", ". *"} {
		if !strings.Contains(got, want) {
			t.Errorf("%q is missing from %q", want, got)
		}
	}
	if strings.ContainsAny(got, "▀★") {
		t.Errorf("drawing symbols are left in %q", got)
	}
}
