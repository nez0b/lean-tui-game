package app

import (
	"errors"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/game"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

const tactics1 = "intro/10_tactics/tactics1"

// The first evening: title, story, first mission, solved, next mission.
func TestFirstRun(t *testing.T) {
	d := start(t, nil)
	d.want("title")
	d.see("Begin the voyage", "Star map", "Tactic cards", "Lab", "Quit")
	d.press("enter")
	for i := 0; d.on() == "story"; i++ {
		d.wait(5 * time.Second)
		d.press("enter")
		if i > 40 {
			t.Fatal("the story does not end")
		}
	}
	d.want("mission")
	d.see("Hello, Lean!", "Lesson", "Editor", "Goal")
	d.press("esc") // the selected sorry does not hold you back
	d.want("system")
	d.press("enter")
	d.want("mission")

	s := d.a.top().(*mission)
	d.write("\"Hello, Lean!\"") // the sorry is selected, so typing replaces it
	if !strings.Contains(s.text(), `:= "Hello, Lean!"`) {
		t.Fatalf("typing did not replace the sorry:\n%s", s.text())
	}
	d.press("ctrl+s")
	d.want("reward")
	d.see("Mission complete", "Next mission")
	if r := d.a.St.Missions[s.m.Key()]; r.Stars != 3 {
		t.Errorf("%d stars, want 3", r.Stars)
	}
	d.press("enter")
	d.want("mission")
	if next := d.a.top().(*mission).m; next == s.m || next.Unit != s.m.Unit {
		t.Errorf("went on to %s", next.Key())
	}

	// Scenes play once.
	d.do(d.a.home())
	d.press("enter")
	d.want("mission")
}

func TestStorySkips(t *testing.T) {
	d := start(t, nil)
	d.press("enter")
	d.want("story")
	d.press("esc")
	for d.on() == "story" {
		d.press("esc")
	}
	d.want("mission")
}

func TestHintsAndSolutionCostStars(t *testing.T) {
	stars := func(d *drive) int { return d.a.St.Missions[tactics1].Stars }

	t.Run("hint", func(t *testing.T) {
		d := start(t, nil).quiet()
		d.open(tactics1)
		d.press("f1")
		d.see("Take a hint?")
		d.press("esc") // declined, so nothing is spent
		if d.a.St.Record(tactics1).Hints != 0 {
			t.Fatal("a declined hint was charged")
		}
		d.press("f1", "enter")
		d.want("hintBox")
		d.press("enter", "ctrl+s")
		if got := stars(d); got != 2 {
			t.Fatalf("%d stars after a hint, want 2", got)
		}
		xp := d.a.St.XP()

		// Starting over wins the third star back.
		d.press("esc")
		s := d.a.top().(*mission)
		d.press("ctrl+n")
		d.write("exact id")
		d.wait(2 * time.Second)
		mine, _ := os.ReadFile(s.m.Path())
		d.press("ctrl+r", "enter")
		if s.text() != s.m.Template {
			t.Fatal("the template did not come back")
		}
		old, _ := filepath.Glob(s.m.Path() + ".*.old")
		if len(old) != 1 {
			t.Fatalf("the old attempt was not kept: %v", old)
		}
		if raw, _ := os.ReadFile(old[0]); string(raw) != string(mine) {
			t.Error("the kept file is not the old attempt")
		}
		d.press("ctrl+s")
		if got := stars(d); got != 3 {
			t.Fatalf("%d stars after a clean attempt, want 3", got)
		}
		if d.a.St.XP() <= xp {
			t.Error("the better result earned nothing")
		}
	})
	t.Run("solution", func(t *testing.T) {
		d := start(t, nil).quiet()
		d.open(tactics1)
		d.press("f4")
		d.see("Open the solution?")
		d.press("enter")
		d.want("solution")
		d.see("Reference proof", "exact hqr (hpq hp)")
		d.press("esc", "ctrl+s")
		if got := stars(d); got != 1 {
			t.Fatalf("%d stars after the solution, want 1", got)
		}
	})
}

func TestQEDCountsSorries(t *testing.T) {
	d := start(t, nil).quiet()
	d.open("intro/00_intro/intro1")
	d.see("One sorry to replace")
	d.press("f8") // the same as ctrl+n, which some browsers keep for themselves
	d.write(`"Hello, Lean!"`)
	d.see("No sorry left. ctrl+s asks Lean for the verdict.")
	for range 14 {
		d.press("ctrl+z")
	}
	d.see("One sorry left.")
}

func TestVerdicts(t *testing.T) {
	bad := lean.Diagnostic{Start: lean.Pos{Line: 28, Col: 2}, End: lean.Pos{Line: 28, Col: 7}, Severity: lean.Error, Message: "unknown identifier 'foo'"}
	for _, x := range []struct {
		name string
		r    lean.Result
		see  []string
	}{
		{"unfinished", lean.Result{Outcome: lean.Unfinished}, []string{"3 sorries left"}},
		{"broken", lean.Result{Outcome: lean.Broken, Diagnostics: []lean.Diagnostic{bad}}, []string{"Lean stops at the marked line", "Error"}},
		{"changed", lean.Result{Outcome: lean.OffTask, CheckDiagnostics: []lean.Diagnostic{{Severity: lean.Error, Message: "type mismatch"}}}, []string{"no longer what the", "type mismatch"}},
		{"output", lean.Result{Outcome: lean.WrongOutput, Expected: "one\n", Actual: "two\n"}, []string{"Expected output", "one", "Your output", "two"}},
		{"axiom", lean.Result{Outcome: lean.Smuggled, Axioms: []string{"cheat"}}, []string{"rests on an extra", "cheat"}},
		{"stopped", lean.Result{Outcome: lean.Stopped, Detail: "It took too long."}, []string{"I pulled the plug", "too long"}},
	} {
		t.Run(x.name, func(t *testing.T) {
			eng := newScript()
			eng.verdicts = []lean.Result{x.r}
			d := start(t, eng).quiet()
			d.open(tactics1)
			d.press("ctrl+s")
			d.want("mission")
			d.see(x.see...)
			if r := d.a.St.Missions[tactics1]; r.Solved || r.Stars != 0 {
				t.Error("it was counted as solved")
			}
			d.press("ctrl+s") // the next try passes
			d.want("reward")
		})
	}
	t.Run("no lean", func(t *testing.T) {
		eng := newScript()
		eng.err = errors.New("lean is not installed")
		d := start(t, eng).quiet()
		d.open(tactics1)
		d.press("ctrl+s")
		d.see("I cannot check yet: lean is not installed")
	})
}

// A check of the old text must not count once the player has started over.
func TestRestartDropsRunningCheck(t *testing.T) {
	d := start(t, nil).quiet()
	s := d.open(tactics1)
	_, late := d.a.Update(Key{Name: "ctrl+s"}) // the answer is still on its way
	d.press("ctrl+r", "enter")
	d.do(late)
	d.want("mission")
	if d.a.St.Record(s.m.Key()).Solved {
		t.Error("the old check was counted")
	}
	d.press("ctrl+s")
	d.want("reward")
}

func TestFilesOnDisk(t *testing.T) {
	const theirs = "theorem mine : True := trivial\n"
	open := func(t *testing.T) (*drive, *mission) {
		d := start(t, nil).quiet()
		return d, d.open(tactics1)
	}
	outside := func(t *testing.T, path, text string) {
		if err := curriculum.WriteFile(path, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string { raw, _ := os.ReadFile(path); return string(raw) }

	t.Run("saves by itself", func(t *testing.T) {
		d, s := open(t)
		d.write("exact id")
		d.see("Editor •")
		d.wait(2 * time.Second)
		d.notSee("Editor •")
		if got := read(s.m.Path()); got != s.text() || !strings.Contains(got, "exact id") {
			t.Fatalf("on disk:\n%s", got)
		}
	})
	t.Run("saves when leaving", func(t *testing.T) {
		d, s := open(t)
		d.write("exact id")
		d.press("ctrl+q")
		if !d.quit || !strings.Contains(read(s.m.Path()), "exact id") {
			t.Fatal("the last words were lost")
		}
	})
	t.Run("whole file view keeps edits", func(t *testing.T) {
		d, s := open(t)
		d.write("exact id")
		d.press("ctrl+l")
		d.press("ctrl+q")
		if !strings.Contains(read(s.m.Path()), "exact id") {
			t.Fatal("the edit was lost")
		}
	})
	t.Run("takes outside edits", func(t *testing.T) {
		d, s := open(t)
		outside(t, s.m.Path(), theirs)
		d.wait(2 * time.Second)
		d.see("Loaded the changes", "theorem mine")
	})
	for _, keep := range []string{"mine", "theirs"} {
		t.Run("both changed, keep "+keep, func(t *testing.T) {
			d, s := open(t)
			d.write("exact id")
			mine := s.text()
			outside(t, s.m.Path(), theirs)
			d.wait(3 * time.Second)
			d.see("Two versions")
			want := mine
			if keep == "theirs" {
				d.press("right")
				want = theirs
			}
			d.press("enter")
			d.wait(3 * time.Second)
			d.want("mission")
			if s.text() != want || read(s.m.Path()) != want {
				t.Errorf("editor:\n%s\ndisk:\n%s", s.text(), read(s.m.Path()))
			}
		})
	}
	t.Run("both changed, then quit", func(t *testing.T) {
		d, s := open(t)
		d.write("exact id")
		mine := s.text()
		outside(t, s.m.Path(), theirs)
		d.press("ctrl+q")
		if read(s.m.Path()) != theirs {
			t.Error("the other program's work was overwritten")
		}
		kept, _ := filepath.Glob(strings.TrimSuffix(s.m.Path(), ".lean") + "-from-the-game-*.lean")
		if len(kept) != 1 || read(kept[0]) != mine {
			t.Errorf("our version is gone: %v", kept)
		}
	})
	t.Run("check takes outside edits", func(t *testing.T) {
		d, s := open(t)
		outside(t, s.m.Path(), theirs)
		d.press("ctrl+s")
		d.want("reward")
		if s.text() != theirs {
			t.Error("the old text was checked")
		}
	})
	t.Run("check does not overwrite", func(t *testing.T) {
		d, s := open(t)
		d.write("exact id")
		outside(t, s.m.Path(), theirs)
		d.press("ctrl+s")
		d.see("Two versions")
	})
	t.Run("outside editor", func(t *testing.T) {
		d, s := open(t)
		t.Setenv("VISUAL", "true")
		d.press("ctrl+e")
		if len(d.ran) != 1 {
			t.Fatalf("started %v", d.ran)
		}
		if read(s.m.Path()) != s.m.Template {
			t.Error("the file was not there for the editor")
		}
		outside(t, s.m.Path(), theirs)
		d.send(edited{key: s.m.Key()})
		d.see("theorem mine")
	})
}

func TestOutsideEditorCommands(t *testing.T) {
	bin := t.TempDir()
	for _, n := range []string{"nvim", "code", "hx", "odd"} {
		if err := os.WriteFile(filepath.Join(bin, n), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)
	for _, x := range []struct{ visual, editor, want string }{
		{"", "", "nvim +7 f.lean"},
		{"code -w", "nvim", "code -w --goto f.lean:7"},
		{"", "hx", "hx f.lean:7"},
		{"missing", "odd -x", "odd -x f.lean"},
	} {
		t.Setenv("VISUAL", x.visual)
		t.Setenv("EDITOR", x.editor)
		cmd := outsideEditor("f.lean", 7)
		if got := strings.Join(append([]string{filepath.Base(cmd.Path)}, cmd.Args[1:]...), " "); got != x.want {
			t.Errorf("%q %q: %q, want %q", x.visual, x.editor, got, x.want)
		}
	}
	t.Setenv("PATH", "")
	if outsideEditor("f.lean", 7) != nil {
		t.Error("found an editor where there is none")
	}
}

func TestLocks(t *testing.T) {
	d := start(t, nil).quiet()
	cat := d.a.Cat
	intro := cat.Course("intro")
	d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, intro, nil)))
	s := d.a.top().(*system)
	d.see("locked")
	d.press("right", "enter")
	if s.at != 1 || s.inside {
		t.Fatalf("landed on a locked planet (planet %d, inside %v)", s.at, s.inside)
	}
	d.see("Basic Values is still")

	for _, m := range intro.Units[0].Missions {
		d.a.St.Solve(cat, m, d.now)
	}
	d.press("enter")
	if !s.inside {
		t.Fatal("the planet did not open")
	}
	d.press("enter")
	d.want("mission")

	d.do(d.a.home(newSystem(d.a, intro, nil)))
	s = d.a.top().(*system)
	d.press("end", "enter")
	if s.inside {
		t.Fatal("the last planet is open")
	}
	d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, cat.Course("optimization"), nil))) // as the palette does
	d.see("Locked. Most of")
	d.press("enter")
	d.see("Convexity and Smoothness is still")
	d.do(d.a.home(&settings{}))
	d.see("Planet locks")
	d.press("enter", "esc")
	d.do(d.a.home(newSystem(d.a, intro, nil)))
	s = d.a.top().(*system)
	d.press("end", "enter")
	if !s.inside {
		t.Error("turning the locks off did nothing")
	}
}

func TestSettingsStay(t *testing.T) {
	d := start(t, nil)
	d.do(d.a.home(&settings{}))
	d.press("down", "enter", "down", "enter", "down", "enter")
	st, _, err := game.LoadState(d.a.Save)
	if err != nil {
		t.Fatal(err)
	}
	if set := st.Settings; set.Theme != "aurora" || !set.ReducedMotion || !set.PlainASCII {
		t.Errorf("saved %+v", set)
	}
	if got := d.a.Frame().Render(true); strings.ContainsAny(got, "─│┌◀▶★▀▄█") {
		t.Error("plain mode still draws special characters")
	}
}

func TestPalette(t *testing.T) {
	d := start(t, nil).quiet()
	d.a.St.Settings.NoLocks = true
	for _, x := range []struct{ query, page, see string }{
		{"star map", "galaxy", "Star map"},
		{"logbook", "logbook", "Flight record"},
		{"tactics1", "mission", "intro and exact"},
		{"von neumann", "mission", "Von Neumann"},
		{"help", "help", "ctrl+p"},
	} {
		d.press("ctrl+p")
		d.want("palette")
		d.write(x.query)
		d.press("enter")
		d.want(x.page)
		d.see(x.see)
		d.do(d.a.home())
	}
	// On a mission it also lists what can be done there.
	d.open(tactics1)
	d.press("ctrl+p")
	d.write("next sorry")
	d.press("enter")
	d.want("mission")
	d.press("ctrl+p", "esc")
	d.want("mission")
	d.press("ctrl+p")
	d.write("zzzzzz")
	d.press("enter")
	d.want("palette")
}

func TestLab(t *testing.T) {
	d := start(t, nil)
	d.do(d.a.home(newLab(d.a)))
	d.press("down", "enter")
	d.see("Name the page")
	d.write("a/b")
	d.press("enter") // not a file name
	d.see("Letters, digits")
	d.press("ctrl+u")
	d.write("my idea")
	d.press("enter")
	d.want("labPage")
	d.see("theorem first")
	path := d.a.top().(*labPage).file.path
	d.press("f8") // onto the sorry
	d.write("exact ⟨hp, hq⟩")
	d.press("esc")
	if raw, err := os.ReadFile(path); err != nil || !strings.Contains(string(raw), "exact ⟨hp, hq⟩") {
		t.Fatalf("on disk: %s %v", raw, err)
	}
	d.want("lab")
	d.see("my idea")

	d.press("down", "down", "r")
	d.press("ctrl+u")
	d.write("lemma one")
	d.press("enter")
	d.see("lemma one")
	d.notSee("my idea")

	d.press("enter") // both the game and another program change the page
	d.want("labPage")
	d.write("-- mine ")
	to := d.a.top().(*labPage).file.path
	if err := os.WriteFile(to, []byte("-- theirs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d.wait(3 * time.Second)
	d.see("Two versions")
	d.press("right", "enter")
	d.see("-- theirs")
	d.press("esc")
	d.want("lab")

	d.press("d", "enter") // Keep is the default
	d.see("lemma one")
	d.press("d", "left", "enter")
	d.notSee("lemma one")
	if _, err := os.Stat(to); !os.IsNotExist(err) {
		t.Error("the page is still on disk")
	}
}

// Everything can be reached with the mouse alone.
func TestMouse(t *testing.T) {
	d := start(t, nil).quiet()
	d.click(tui.ID("menu", 1))
	d.want("galaxy")
	d.click(tui.ID("course", 0))
	d.want("system")
	d.click(tui.ID("unit", 0))
	d.click(tui.ID("mission", 1))
	d.click(tui.ID("mission", 1))
	d.want("mission")
	s := d.a.top().(*mission)

	at := func(id string) tui.Zone {
		d.a.Frame()
		for _, z := range d.a.zones {
			if z.ID == id {
				return z
			}
		}
		t.Fatalf("no area %q", id)
		return tui.Zone{}
	}
	ed := at("editor")
	d.send(tea.MouseClickMsg{X: ed.X + 6, Y: ed.Y, Button: tea.MouseLeft})
	d.send(tea.MouseMotionMsg{X: ed.X + 12, Y: ed.Y, Button: tea.MouseLeft})
	d.send(tea.MouseReleaseMsg{X: ed.X + 12, Y: ed.Y, Button: tea.MouseLeft})
	if s.ed.Selected() == "" {
		t.Error("dragging selected nothing")
	}
	was := s.ed.Selected()
	d.send(tea.MouseMotionMsg{X: ed.X + 2, Y: ed.Y})
	if s.ed.Selected() != was {
		t.Error("moving the mouse without the button changed the selection")
	}
	le := at("lesson")
	d.send(tea.MouseWheelMsg{X: le.X + 2, Y: le.Y + 2, Button: tea.MouseWheelDown})
	d.a.Frame()
	if s.lesson.top == 0 {
		t.Error("the wheel did not scroll the lesson")
	}
	d.click("key:f1")
	d.click(tui.ID("button", 1))
	d.want("mission")
	d.click("key:ctrl+s")
	d.want("reward")
	d.click(tui.ID("button", 3))
	d.want("system")
	d.click("key:esc") // from the mission list to the planets
	d.click("key:esc")
	d.want("galaxy")
	d.click("key:esc")
	d.want("title")
	d.click(tui.ID("menu", 8))
	if !d.quit {
		t.Error("Quit did not quit")
	}
}

var sizes = [][2]int{{80, 24}, {120, 36}, {200, 50}, {MinW, MinH}}

// Every mission, guide, picture and card can be opened at any size. The work is
// dealt out to several players at once.
func TestEverythingOpens(t *testing.T) {
	const players = 8
	for p := range players {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			openAll(t, func(i int) bool { return i%players == p })
		})
	}
}

// openAll visits the units and cards whose number is picked.
func openAll(t *testing.T, mine func(i int) bool) {
	d := start(t, nil).quiet()
	d.a.St.Settings.NoLocks = true
	draw := func(what string) {
		t.Helper()
		defer func() {
			if e := recover(); e != nil {
				t.Fatalf("%s: %v", what, e)
			}
		}()
		for _, z := range sizes {
			d.a.w, d.a.h = z[0], z[1]
			d.a.Frame()
		}
	}
	number := 0
	for _, c := range d.a.Cat.Courses {
		for i, u := range c.Units {
			if number++; !mine(number) {
				continue
			}
			for _, m := range u.Missions {
				d.do(d.a.home(newMission(d.a, m)))
				draw(m.Key())
				d.press("f5", "f5")
				draw(m.Key() + " goal")
				if m.Hint != "" {
					d.do(d.a.push(&hintBox{m: m, strength: 2}))
					draw(m.Key() + " hint")
				}
				if m.Solution != "" {
					d.do(d.a.push(&solution{m: m}))
					draw(m.Key() + " solution")
				}
				d.do(d.a.push(newReward(d.a, m, game.Reward{Stars: 1, XP: 10, UnitDone: true, CourseDone: true, LevelBefore: 1, LevelAfter: 2, Opened: []*curriculum.Unit{u}})))
				draw(m.Key() + " reward")
			}
			d.do(d.a.home(newCodex(d.a, u)))
			draw(u.Key() + " guide")
			s := newSystem(d.a, c, nil)
			s.at = i
			d.do(d.a.home(s))
			draw(u.Key() + " planet")
			d.do(d.a.home(newPictures(d.a, u)))
			for range 40 {
				draw(u.Key() + " picture")
				d.press("right")
			}
			scene := d.a.unitStory(u)
			for _, lines := range [][]string{scene.Arrive, scene.Clear} {
				if len(lines) > 0 {
					d.do(d.a.push(&story{heading: u.ID, lines: lines, at: len(lines) - 1, since: -1e6}))
					draw(u.Key() + " story")
					d.a.drop()
				}
			}
		}
	}
	for i, c := range d.a.Lib.Cards {
		if mine(i) {
			d.do(d.a.home(newCards(d.a, c.ID)))
			draw(c.ID)
		}
	}
}

// Random keys and clicks must never crash the game or lose the player.
func TestMonkey(t *testing.T) {
	keys := strings.Fields("up down left right enter esc tab shift+tab space backspace delete home end pgup pgdown " +
		"f1 f2 f3 f4 f5 f6 f7 f8 ctrl+s ctrl+n ctrl+e ctrl+r ctrl+l ctrl+p ctrl+a ctrl+c ctrl+x ctrl+v ctrl+z ctrl+y ctrl+/ " +
		"shift+left shift+right shift+up shift+down alt+up alt+down ctrl+left ctrl+right a b h j k l n p r d ? \\ ( ⟨ → 1 t o")
	n := 1500
	if testing.Short() {
		n = 200
	}
	for seed := range uint64(6) {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(seed, 7))
			d := start(t, nil)
			d.a.St.Settings.NoLocks = seed%2 == 0
			var trail []string
			defer func() {
				if e := recover(); e != nil {
					t.Fatalf("crash: %v\nlast steps: %s\n%s", e, strings.Join(trail[max(0, len(trail)-25):], " "), debug.Stack())
				}
			}()
			for range n {
				switch x := r.IntN(20); {
				case x < 13:
					k := keys[r.IntN(len(keys))]
					trail = append(trail, d.on()+":"+k)
					d.press(k)
				case x < 17 && len(d.a.zones) > 0:
					z := d.a.zones[r.IntN(len(d.a.zones))]
					trail = append(trail, d.on()+":click "+z.ID)
					X, Y := z.X+r.IntN(max(z.W, 1)), z.Y+r.IntN(max(z.H, 1))
					d.send(tea.MouseClickMsg{X: X, Y: Y, Button: tea.MouseLeft})
					d.send(tea.MouseMotionMsg{X: X + r.IntN(9) - 4, Y: Y + r.IntN(5) - 2, Button: tea.MouseLeft})
					d.send(tea.MouseReleaseMsg{X: X, Y: Y, Button: tea.MouseLeft})
				case x == 17:
					d.send(tea.MouseWheelMsg{X: r.IntN(d.a.w), Y: r.IntN(d.a.h), Button: tea.MouseWheelDown})
				case x == 18:
					z := append(sizes, [2]int{20, 5}, [2]int{1, 1}, [2]int{300, 80})[r.IntN(len(sizes)+3)]
					trail = append(trail, "resize")
					d.send(tea.WindowSizeMsg{Width: z[0], Height: z[1]})
				default:
					d.wait(500 * time.Millisecond)
				}
				if d.quit { // start again where the save left off
					d.quit, d.a.quitting = false, false
				}
				if len(d.a.stack) == 0 || len(d.a.stack) > 400 {
					t.Fatalf("%d pages are open", len(d.a.stack))
				}
			}
		})
	}
}

// The lesson takes more room while it is read, and gives it back.
func TestLessonWidens(t *testing.T) {
	d := start(t, nil).quiet()
	d.a.w, d.a.h = 120, 36
	s := d.open("berkeley/Lec1/first_proofs")
	edge := func() int { return strings.Index(d.text(), "╮") }
	narrow := edge()
	for s.focus != onLesson {
		d.press("f5")
	}
	if wide := edge(); wide <= narrow {
		t.Errorf("the lesson pane ends at %d while it is read, at %d otherwise", wide, narrow)
	}
	for s.focus != onEditor {
		d.press("f5")
	}
	if edge() != narrow {
		t.Error("the lesson pane stays wide")
	}
}

// A window that is too small says so, and in VS Code also what to click.
func TestTooSmall(t *testing.T) {
	d := start(t, nil).quiet()
	d.a.w, d.a.h = 40, 14 // the terminal strip VS Code starts with is 70 by 14
	t.Setenv("TERM_PROGRAM", "")
	d.see("Please enlarge the window")
	if strings.Contains(d.text(), "Maximize Panel") {
		t.Error("VS Code's button is mentioned outside VS Code")
	}
	t.Setenv("TERM_PROGRAM", "vscode")
	d.see("Please enlarge the window", "Click Maximize Panel, left of the ×", "and close the Chat and Explorer bars.")
}
