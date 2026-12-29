package art

import (
	"math"
	"strings"

	"leanvoyage/internal/tui"
)

// Mood is how the co-pilot feels about things.
type Mood int

const (
	Calm Mood = iota
	Happy
	Worried
	Thinking
	Sleepy
)

// The robot is a small picture: a antenna light, l its stalk, w body, s shade,
// v visor, r chest light, b boots. Eyes and mouth are added per mood.
var robotPixels = strings.Split(strings.TrimSpace(`
.......aa.......
.......ll.......
...wwwwwwwwww...
..wwwwwwwwwwwws.
..wvvvvvvvvvvws.
..wvvvvvvvvvvws.
..wvvvvvvvvvvws.
..wvvvvvvvvvvws.
..wvvvvvvvvvvws.
..swwwwwwwwwwss.
....ssssssss....
..wwwwwwwwwwww..
.w.wwwwrrwwww.s.
.w.wwwwrrwwww.s.
...swwwwwwwws...
....bb....bb....`), "\n")

var faces = map[Mood][]string{ // rows 5 to 8 of the picture, columns 4 to 11
	Calm:     {".e....e.", ".e....e.", "........", "...mm..."},
	Happy:    {".e....e.", "e.e..e.e", "........", "..mmmm.."},
	Worried:  {"e......e", ".e....e.", "........", "..m.m..."},
	Thinking: {"........", "ee....ee", "........", "...mmm.."},
	Sleepy:   {"........", "ee....ee", "........", "...m...."},
}

// RobotW and RobotH are the size of the robot in cells.
const RobotW, RobotH = 16, 9

// Robot draws QED hovering in a window of RobotW by RobotH cells.
func Robot(c *tui.Canvas, th *Theme, mood Mood, t float64) {
	px := NewPixels(c)
	bob := int(math.Round(math.Sin(t*1.8)*0.8 + 0.8))
	face := faces[mood]
	if (mood == Calm || mood == Thinking) && math.Mod(t, 4.3) > 4.1 {
		face = []string{"........", "ee....ee", "........", "...mm..."} // a blink
	}
	pulse := 0.5 + 0.5*math.Sin(t*3)
	cols := map[byte]tui.Color{
		'a': tui.Mix(th.Accent2, h(0xffffff), pulse*0.7), 'l': h(0x8b93b8), 'w': h(0xe6eaf8), 's': h(0x9aa3c7),
		'v': h(0x141a38), 'r': tui.Mix(th.Accent, h(0xffffff), 0.5*pulse), 'b': h(0x6d76a0),
	}
	eye := map[Mood]tui.Color{Calm: th.Accent, Happy: th.Good, Worried: th.Warn, Thinking: th.Accent3, Sleepy: th.Dim}[mood]
	if th.Light() {
		eye = tui.Mix(eye, h(0xffffff), 0.45)
		cols['w'], cols['s'] = h(0xc9cfe6), h(0x8790b5)
	}
	for y, row := range robotPixels {
		for x := range len(row) {
			if row[x] != '.' {
				px.Set(x, y+bob, cols[row[x]], 1)
			}
		}
	}
	for y, row := range face {
		for x := range len(row) {
			switch row[x] {
			case 'e':
				px.Set(x+4, y+5+bob, eye, 1)
			case 'm':
				px.Set(x+4, y+5+bob, tui.Mix(eye, cols['v'], 0.35), 1)
			}
		}
	}
	px.Flush()
}

// SmallRobot is the three-line version beside a line of speech.
func SmallRobot(c *tui.Canvas, th *Theme, mood Mood, t float64) {
	eyes := map[Mood]string{Calm: "◉ ◉", Happy: "^ ^", Worried: "◉_◉", Thinking: "● ○", Sleepy: "- -"}[mood]
	if mood == Calm && math.Mod(t, 4.3) > 4.1 {
		eyes = "- -"
	}
	col := map[Mood]tui.Color{Calm: th.Accent, Happy: th.Good, Worried: th.Warn, Thinking: th.Accent3, Sleepy: th.Dim}[mood]
	c.Draw(0, 0, "╭──┴──╮", tui.FG(th.Dim))
	c.Draw(0, 1, "│     │", tui.FG(th.Dim))
	c.Draw(2, 1, eyes, tui.FG(col).With(tui.Bold))
	c.Draw(0, 2, "╰┬───┬╯", tui.FG(th.Dim))
}
