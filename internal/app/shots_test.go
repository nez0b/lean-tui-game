package app

import (
	"fmt"
	"os"
	"testing"
	"time"

	"leanvoyage/internal/art"
	"leanvoyage/internal/game"
)

// progressed fills a save with some history, so that maps and stars show.
func (d *drive) progressed(n int) {
	ms := d.a.Cat.Missions()
	for i, m := range ms[:n] {
		r := d.a.St.Record(m.Key())
		if i%4 == 1 {
			r.Hints = 1
		}
		d.a.St.Solve(d.a.Cat, m, d.now.AddDate(0, 0, (i-n)/3))
	}
	d.a.St.Achievements = map[string]time.Time{}
	d.a.St.Solve(d.a.Cat, ms[0], d.now)
	_ = game.Achievements
}

// TestShots takes pictures of every page for a person to look at. Run with
// SHOTS=folder; scripts/shot.sh turns the pages into images.
func TestShots(t *testing.T) {
	if os.Getenv("SHOTS") == "" {
		t.Skip("set SHOTS to a folder")
	}
	for _, size := range [][2]int{{80, 24}, {120, 36}, {200, 50}} {
		t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
			t.Parallel()
			d := start(t, realEngine(t))
			d.a.w, d.a.h = size[0], size[1]
			name := func(s string) string { return fmt.Sprintf("%s-%d", s, size[0]) }
			shot := func(s string) { d.wait(200 * time.Millisecond); d.shot(name(s)) }
			d.wait(2 * time.Second)
			shot("title-new")
			d.press("enter")
			d.wait(4 * time.Second)
			shot("story")
			d.quiet().progressed(70)
			d.do(d.a.home())
			shot("title")
			d.press("down", "enter")
			shot("galaxy")
			d.press("enter")
			shot("system")
			d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, d.a.Cat.Course("intro"), nil)))
			shot("system-intro")
			delete(d.a.St.Missions, "intro/10_tactics/tactics1")
			s := d.open("intro/10_tactics/tactics1")
			d.listen("the first goal", func() bool { return s.have && len(s.goals.Goals) > 0 })
			shot("mission")
			d.press("f1")
			shot("hint-ask")
			d.press("enter")
			shot("hint")
			d.press("esc", "f4")
			shot("solution-ask")
			d.press("enter")
			shot("solution")
			d.press("f3")
			r := d.a.top().(*replay)
			d.listen("the replay", func() bool { return !r.waiting })
			d.press("right", "right")
			shot("replay")
			d.press("esc", "f7", "right")
			shot("pictures")
			d.press("esc", "f2")
			shot("cards")
			d.press("esc", "f6")
			shot("codex")
			d.press("esc", "ctrl+p")
			d.write("induc")
			shot("palette")
			d.press("esc")
			d.do(d.a.home(&logbook{}))
			shot("logbook")
			d.do(d.a.home(&settings{}))
			shot("settings")
			d.do(d.a.home(newLab(d.a)))
			shot("lab")
			d.do(d.a.home(newBlueprint(d.a, nil)))
			shot("blueprint")
			d.do(d.a.home(newBlueprint(d.a, d.a.Cat.Mission("optimization/Minimax/von_neumann"))))
			shot("blueprint-boss")
			d.press("?")
			shot("help")
			d.press("esc")
			d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, d.a.Cat.Course("berkeley"), nil)))
			shot("system-berkeley")
			s = d.open("berkeley/Lec4/sensitivity_on_a_path")
			d.listen("a Berkeley goal", func() bool { return s.have && len(s.goals.Goals) > 0 })
			shot("mission-berkeley")
			for s.focus != onLesson {
				d.press("f5")
			}
			shot("lesson-berkeley")
			d.press("f5")
			d.press("f7", "right", "right", "right")
			shot("pictures-berkeley")
			d.press("esc", "f6")
			shot("codex-berkeley")

			// A mistake, its explanation, and the win.
			s = d.open("intro/10_tactics/tactics1")
			d.listen("the first goal", func() bool { return s.have && len(s.goals.Goals) > 0 })
			d.write("exact P")
			d.listen("the error", func() bool { return len(s.ed.Marks) > 0 })
			shot("mistake")
			d.press("ctrl+s")
			d.wait(3 * time.Second)
			shot("rejected")
			if err := s.m.Write(s.m.Solution); err != nil { // as another editor would
				t.Fatal(err)
			}
			d.wait(3 * time.Second)
			d.press("ctrl+s")
			shot("reward")
			d.press("esc")
			m := d.a.Cat.Mission("optimization/Minimax/von_neumann")
			s = d.open(m.Key())
			d.listen("the boss's goal", func() bool { return s.have && len(s.goals.Goals) > 0 })
			shot("boss")
			for i, theme := range []string{"aurora", "ember", "daylight"} {
				d.a.th = art.ThemeByID(theme)
				d.wait(100 * time.Millisecond)
				shot("boss-" + theme)
				d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, d.a.Cat.Courses[i], nil)))
				shot("system-" + theme)
				d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, m.Unit.Course, m), newMission(d.a, m)))
			}
			d.a.th = art.ThemeByID("")
			d.a.St.Settings.PlainASCII = true
			shot("boss-plain")
			d.do(d.a.home())
			shot("title-plain")
			d.do(d.a.home(newGalaxy(d.a)))
			shot("galaxy-plain")
		})
	}
}
