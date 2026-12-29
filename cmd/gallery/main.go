// Gallery writes the scenery to a web page, to look at it closely.
//
//	go run ./cmd/gallery [-theme id] [-t seconds] FILE.html
package main

import (
	"flag"
	"fmt"
	"os"

	"leanvoyage/internal/art"
	"leanvoyage/internal/tui"
)

func main() {
	theme := flag.String("theme", "", "theme id")
	t := flag.Float64("t", 5, "time in seconds")
	flag.Parse()
	th := art.ThemeByID(*theme)
	c := tui.New(150, 62)
	c.Fill(th.BG)
	art.Sky(c, th, *t, 3)
	art.Letters(c, 42, 1, "LEAN VOYAGE", *t, th.Accent, th.Accent3, th.Accent2)
	for i, b := range []string{"ocean", "desert", "lava", "ice", "gas", "jungle", "crystal", "ringed", "storm", "moonrock"} {
		s := c.Sub(i%5*30, 7+i/5*13, 30, 12)
		px := art.NewPixels(s)
		art.Planet(px, 14.5, 11.5, 9, b, *t, i, 0, th.BG)
		px.Flush()
		s.Draw(1, 11, b, tui.FG(th.Dim))
	}
	for i, p := range []string{"cyan", "violet", "amber", "green", "rose", "ice"} {
		art.Galaxy(c.Sub(i*25, 33, 24, 9), th.Palette(p), *t, i, float64(i/5)*0.7, th.Light())
	}
	for i := range 5 {
		art.Robot(c.Sub(2+i*18, 44, art.RobotW, art.RobotH), th, art.Mood(i), *t)
		art.SmallRobot(c.Sub(100+i*9, 45, 8, 3), th, art.Mood(i), *t)
	}
	for i, b := range []string{"ocean", "lava", "ringed", "ice", "gas"} {
		px := art.NewPixels(c.Sub(100+i*9, 49, 9, 4))
		art.Planet(px, 4, 3.5, 3, b, *t, i, float64(i)*0.2, th.BG)
		px.Flush()
	}
	art.Burst(c.Sub(30, 52, 90, 10), th, 0.8, 1)
	if err := os.WriteFile(flag.Arg(0), []byte(c.HTML(false)), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
