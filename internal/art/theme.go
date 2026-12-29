// Package art paints the scenery: themes, stars, planets, galaxies, the robot
// and the lettering. Everything is a function of time, so a frozen clock gives
// the same picture every time.
package art

import "leanvoyage/internal/tui"

// Theme is the colour scheme of the whole game.
type Theme struct {
	ID, Name string

	BG, Panel, Raised, Border      tui.Color
	Faint, Dim, Text, Bright       tui.Color
	Accent, Accent2, Accent3       tui.Color
	Good, Warn, Bad, Goal, Star    tui.Color
	Nebula                         []tui.Color
	Keyword, Tactic, Type, Literal tui.Color
	Comment, Symbol                tui.Color
}

func h(v uint32) tui.Color { return tui.Hex(v) }

// Themes in menu order. The first is the default.
var Themes = []Theme{
	{
		ID: "deep-field", Name: "Deep Field",
		BG: h(0x0a0c1a), Panel: h(0x10142a), Raised: h(0x1c2344), Border: h(0x35407a),
		Faint: h(0x4a5488), Dim: h(0x8791c4), Text: h(0xd5dbf7), Bright: h(0xffffff),
		Accent: h(0x4fd8ff), Accent2: h(0xff6ac1), Accent3: h(0x9d7bff),
		Good: h(0x5cf2a5), Warn: h(0xffc65c), Bad: h(0xff6b81), Goal: h(0xffa657), Star: h(0xffe066),
		Nebula:  []tui.Color{h(0x2b1a5a), h(0x0d3b5c), h(0x4a1648)},
		Keyword: h(0xff6ac1), Tactic: h(0x4fd8ff), Type: h(0x9fe8c5), Literal: h(0xffc65c), Comment: h(0x66709f), Symbol: h(0xb7a5ff),
	},
	{
		ID: "aurora", Name: "Aurora",
		BG: h(0x061513), Panel: h(0x0a1f1c), Raised: h(0x13342f), Border: h(0x24594f),
		Faint: h(0x3c6f65), Dim: h(0x7fb0a4), Text: h(0xd3efe6), Bright: h(0xffffff),
		Accent: h(0x5df2c0), Accent2: h(0xb48cff), Accent3: h(0x58b8ff),
		Good: h(0x9cf26b), Warn: h(0xf7d064), Bad: h(0xff7a7a), Goal: h(0xffb86b), Star: h(0xfff07a),
		Nebula:  []tui.Color{h(0x0b4a3f), h(0x123a63), h(0x3a2a6b)},
		Keyword: h(0xb48cff), Tactic: h(0x5df2c0), Type: h(0x8fd3ff), Literal: h(0xf7d064), Comment: h(0x5b857b), Symbol: h(0xa8e6d4),
	},
	{
		ID: "ember", Name: "Ember",
		BG: h(0x160d0a), Panel: h(0x21140f), Raised: h(0x38221a), Border: h(0x6b4230),
		Faint: h(0x7d5542), Dim: h(0xbd957f), Text: h(0xf5e3d7), Bright: h(0xffffff),
		Accent: h(0xffa94d), Accent2: h(0xff6f61), Accent3: h(0xe8c07d),
		Good: h(0xa8d66b), Warn: h(0xffd166), Bad: h(0xff5d5d), Goal: h(0x7fd1d8), Star: h(0xffe27a),
		Nebula:  []tui.Color{h(0x4a1c10), h(0x3d2a0e), h(0x3a1030)},
		Keyword: h(0xff6f61), Tactic: h(0xffa94d), Type: h(0x9fd3c7), Literal: h(0xffd166), Comment: h(0x90705f), Symbol: h(0xe8c07d),
	},
	{
		ID: "daylight", Name: "Daylight",
		BG: h(0xf6f4ee), Panel: h(0xfffdf8), Raised: h(0xe6e2d6), Border: h(0xb9b29f),
		Faint: h(0x9a9382), Dim: h(0x6b6658), Text: h(0x2b2a26), Bright: h(0x000000),
		Accent: h(0x0b6fa8), Accent2: h(0xb5267b), Accent3: h(0x5b45b0),
		Good: h(0x1d7a45), Warn: h(0x9a6200), Bad: h(0xc02b3c), Goal: h(0xb34a00), Star: h(0xb98500),
		Nebula:  []tui.Color{h(0xdfe6f2), h(0xf0e2ea), h(0xe6ecdf)},
		Keyword: h(0xb5267b), Tactic: h(0x0b6fa8), Type: h(0x1d6f5c), Literal: h(0x9a6200), Comment: h(0x8b8574), Symbol: h(0x5b45b0),
	},
}

// ThemeByID finds a theme, or the default.
func ThemeByID(id string) *Theme {
	for i := range Themes {
		if Themes[i].ID == id {
			return &Themes[i]
		}
	}
	return &Themes[0]
}

// Light reports whether the theme has a bright background.
func (t *Theme) Light() bool { return t.BG.Luma() > 0.5 }

// Role finds the colour of a diagram role.
func (t *Theme) Role(name string) tui.Color {
	switch name {
	case "good":
		return t.Good
	case "bad":
		return t.Bad
	case "warn":
		return t.Warn
	case "accent":
		return t.Accent
	case "accent2":
		return t.Accent2
	case "goal":
		return t.Goal
	case "star":
		return t.Star
	case "dim":
		return t.Dim
	}
	return t.Text
}

// Palette is the colours of a galaxy, from core to rim.
func (t *Theme) Palette(name string) []tui.Color {
	p, ok := map[string][]tui.Color{
		"cyan":   {h(0xe8fbff), h(0x4fd8ff), h(0x2a6df0)},
		"violet": {h(0xf7ecff), h(0xb48cff), h(0x6a3be0)},
		"amber":  {h(0xfff6dc), h(0xffc65c), h(0xe0602a)},
		"green":  {h(0xeaffef), h(0x5cf2a5), h(0x159a7a)},
		"rose":   {h(0xffeef6), h(0xff6ac1), h(0xb0268f)},
		"ice":    {h(0xffffff), h(0xbfe6ff), h(0x6f9fd8)},
	}[name]
	if !ok {
		p = []tui.Color{t.Bright, t.Accent, t.Accent3}
	}
	if t.Light() {
		out := make([]tui.Color, len(p))
		for i, c := range p {
			out[i] = tui.Mix(c, h(0x000000), 0.55-0.1*float64(i))
		}
		return out
	}
	return p
}
