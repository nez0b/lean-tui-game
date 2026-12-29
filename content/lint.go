package content

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
)

// Size limits: a picture must fit an 80x24 terminal with a frame around it.
const (
	MaxArtWidth    = 68
	MaxArtHeight   = 15
	MaxCaption     = 132
	MaxStoryLine   = 170
	MaxShapeWidth  = 34
	MaxPictureSize = 60
)

// Roles are the colour names a diagram may use.
var Roles = map[string]bool{"good": true, "bad": true, "warn": true, "accent": true, "accent2": true, "goal": true, "dim": true, "star": true}

// Biomes are the planet looks the renderer knows.
var Biomes = map[string]bool{"ocean": true, "desert": true, "lava": true, "ice": true, "gas": true, "jungle": true, "crystal": true, "ringed": true, "storm": true, "moonrock": true}

// Palettes are the galaxy colour schemes the renderer knows.
var Palettes = map[string]bool{"cyan": true, "violet": true, "amber": true, "green": true, "rose": true, "ice": true}

// artExtra lists symbols outside ASCII, box drawing and block elements that
// terminals draw one cell wide and that pictures may use.
const artExtra = "→←↔⇒⇐⇔↦↑↓↗↘↙↖∀∃∄∧∨¬∈∉⊆⊂∪∩∅⊢⊥⊤≤≥≠≈≡∘∣·•×÷±∑∏∫√∞∂∇⟨⟩⟪⟫‖⌊⌋⌈⌉" +
	"αβγδεζηθικλμνξπρστυφχψωΓΔΘΛΞΠΣΦΨΩℕℤℚℝℂℓ𝒞" +
	"₀₁₂₃₄₅₆₇₈₉ₐₑₕᵢⱼₖₗₘₙₒₚᵣₛₜᵤᵥₓ₊₋₌⁰¹²³⁴⁵⁶⁷⁸⁹⁻⁺ᵀᵃᵇᵈᵏⁿᵐⁱʲ" +
	"★☆●○◉◌◍◐◑◒◓◆◇■□▪▫▲△▶▷▼▽◀◁✓✗✦✧⋆∙⋮⋯…°′″–—‘’“”"

func artRune(r rune) bool {
	switch {
	case r >= 0x20 && r < 0x7f: // ASCII
	case r >= 0x2500 && r <= 0x259f: // box drawing, block elements
	case r >= 0x2800 && r <= 0x28ff: // braille, used for plots
	case strings.ContainsRune(artExtra, r):
	default:
		return false
	}
	return true
}

func checkArt(where string, lines []string, maxW, maxH int) (out []string) {
	if len(lines) == 0 {
		out = append(out, where+": empty picture")
	}
	if len(lines) > maxH {
		out = append(out, fmt.Sprintf("%s: %d lines tall, limit %d", where, len(lines), maxH))
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w > maxW {
			out = append(out, fmt.Sprintf("%s line %d: %d columns wide, limit %d", where, i+1, w, maxW))
		}
		for _, r := range l {
			if !artRune(r) {
				out = append(out, fmt.Sprintf("%s line %d: character %q (U+%04X) is not on the safe list", where, i+1, r, r))
				break
			}
		}
	}
	return append(out, checkBoxes(where, lines)...)
}

// checkBoxes follows every box edge: a corner or tee that points at a
// neighbour needs that neighbour to point back. This catches the usual slip in
// ASCII art, a border shifted by one column.
func checkBoxes(where string, lines []string) (out []string) {
	const up, down, left, right = 1, 2, 4, 8
	arms := map[rune]int{'─': left | right, '│': up | down, '┌': down | right, '┐': down | left, '└': up | right, '┘': up | left,
		'├': up | down | right, '┤': up | down | left, '┬': left | right | down, '┴': left | right | up, '┼': up | down | left | right,
		'╭': down | right, '╮': down | left, '╰': up | right, '╯': up | left,
		'═': left | right, '║': up | down, '╔': down | right, '╗': down | left, '╚': up | right, '╝': up | left,
		'╠': up | down | right, '╣': up | down | left, '╦': left | right | down, '╩': left | right | up, '╬': up | down | left | right,
		'╞': up | down | right, '╡': up | down | left}
	corner := func(r rune) bool { return arms[r] != 0 && r != '─' && r != '│' && r != '═' && r != '║' }
	grid := make([][]rune, len(lines))
	for i, l := range lines {
		grid[i] = []rune(l)
	}
	at := func(y, x int) rune {
		if y < 0 || y >= len(grid) || x < 0 || x >= len(grid[y]) {
			return ' '
		}
		return grid[y][x]
	}
	for y, row := range grid {
		for x, r := range row {
			if !corner(r) {
				continue
			}
			for _, d := range []struct{ arm, back, dy, dx int }{{up, down, -1, 0}, {down, up, 1, 0}, {left, right, 0, -1}, {right, left, 0, 1}} {
				if arms[r]&d.arm == 0 {
					continue
				}
				n := at(y+d.dy, x+d.dx)
				// Labels and arrow heads may sit on an edge; blank space may not.
				if (d.dy != 0 && (n == ' ' || (arms[n] != 0 && arms[n]&d.back == 0))) || (d.dx != 0 && arms[n] != 0 && arms[n]&d.back == 0) || (d.dx != 0 && n == ' ') {
					out = append(out, fmt.Sprintf("%s line %d col %d: %q does not connect to %q", where, y+1, x+1, r, n))
				}
			}
		}
	}
	return out
}

func checkLines(where string, lines []string, min, max int) (out []string) {
	if len(lines) < min || len(lines) > max {
		out = append(out, fmt.Sprintf("%s: %d lines, want %d to %d", where, len(lines), min, max))
	}
	for i, l := range lines {
		if ansi.StringWidth(l) > MaxStoryLine {
			out = append(out, fmt.Sprintf("%s line %d: too long (%d, limit %d)", where, i+1, ansi.StringWidth(l), MaxStoryLine))
		}
		for _, r := range l {
			if !artRune(r) && !unicode.IsLetter(r) {
				out = append(out, fmt.Sprintf("%s line %d: character %q", where, i+1, r))
			}
		}
	}
	return out
}

// Lint reports everything wrong with the pictures and text. Units is the list
// of "course/unit" ids that must have a story and a diagram; nil skips that.
func (l *Library) Lint(units []string) []string {
	var out []string
	for id, s := range l.Stories {
		if !Palettes[s.Galaxy.Palette] {
			out = append(out, fmt.Sprintf("story %s: unknown palette %q", id, s.Galaxy.Palette))
		}
		out = append(out, checkLines("story "+id+" opening", s.Opening, 2, 6)...)
		out = append(out, checkLines("story "+id+" ending", s.Ending, 2, 6)...)
		planets := map[string]string{}
		for u, us := range s.Units {
			where := "story " + id + "/" + u
			if us.Title == "" || ansi.StringWidth(us.Title) > 28 {
				out = append(out, where+": title must be 1 to 28 columns")
			}
			if us.Planet == "" || ansi.StringWidth(us.Planet) > 14 {
				out = append(out, where+": planet must be 1 to 14 columns")
			}
			if other := planets[us.Planet]; other != "" {
				out = append(out, where+": planet name also used by "+other)
			}
			planets[us.Planet] = u
			if !Biomes[us.Biome] {
				out = append(out, fmt.Sprintf("%s: unknown biome %q", where, us.Biome))
			}
			out = append(out, checkLines(where+" arrive", us.Arrive, 2, 4)...)
			out = append(out, checkLines(where+" clear", us.Clear, 1, 3)...)
		}
	}
	for _, d := range l.Diagrams {
		where := "diagram " + d.Course + "/" + d.Unit
		if d.Title == "" || ansi.StringWidth(d.Title) > 56 {
			out = append(out, where+": title must be 1 to 56 columns")
		}
		if len(d.Frames) < 1 || len(d.Frames) > 8 {
			out = append(out, fmt.Sprintf("%s: %d frames, want 1 to 8", where, len(d.Frames)))
		}
		for _, role := range d.Paint {
			if !Roles[role] {
				out = append(out, fmt.Sprintf("%s: unknown colour role %q", where, role))
			}
		}
		for i, f := range d.Frames {
			fw := fmt.Sprintf("%s frame %d", where, i+1)
			if f.Caption == "" || ansi.StringWidth(f.Caption) > MaxCaption {
				out = append(out, fmt.Sprintf("%s: caption must be 1 to %d columns", fw, MaxCaption))
			}
			out = append(out, checkArt(fw, f.Lines, MaxArtWidth, MaxArtHeight)...)
		}
	}
	seen := map[string]bool{}
	for _, c := range l.Cards {
		where := "card " + c.ID
		if seen[c.ID] {
			out = append(out, where+": duplicate id")
		}
		seen[c.ID] = true
		if c.Tagline == "" || ansi.StringWidth(c.Tagline) > 72 {
			out = append(out, where+": tagline must be 1 to 72 columns")
		}
		if c.Pack != "core" && c.Pack != "tcs" {
			out = append(out, where+": pack must be core or tcs")
		}
		out = append(out, checkArt(where+" shape", c.Shape, MaxShapeWidth, 9)...)
		if len(c.Steps) == 0 {
			out = append(out, where+": no captured steps (run cmd/capture)")
		}
	}
	for _, c := range l.Cards {
		for _, r := range c.Related {
			if !seen[r] {
				out = append(out, fmt.Sprintf("card %s: related card %q does not exist", c.ID, r))
			}
		}
	}
	for _, e := range l.Errors {
		where := "error " + e.ID
		if e.Title == "" || e.Plain == "" || len(e.Try) == 0 {
			out = append(out, where+": needs a title, a plain explanation and something to try")
		}
		out = append(out, checkArt(where+" picture", e.Picture, MaxPictureSize, 8)...)
	}
	for _, id := range units {
		course, unit, _ := strings.Cut(id, "/")
		if _, ok := l.Stories[course].Units[unit]; !ok {
			out = append(out, "missing story for "+id)
		}
		if len(l.DiagramsFor(course, unit)) == 0 {
			out = append(out, "missing diagram for "+id)
		}
	}
	return out
}
