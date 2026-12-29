package app

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"leanvoyage/internal/engine"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

var update = flag.Bool("update", false, "store the screens as they are now")

// lean plays the part of the Lean server for one message.
func (d *drive) lean(msg any) { d.Helper(); d.send(engineMsg{msg}) }

// goals shows the given goals at the cursor of a mission.
func (d *drive) goals(s *mission, raw ...string) {
	d.Helper()
	g := lean.Goals{InProof: true}
	for _, r := range raw {
		g.Goals = append(g.Goals, lean.ParseGoal(r))
	}
	d.lean(engine.Status{Doc: s.doc, Phase: engine.Ready})
	d.lean(engine.GoalAt{Doc: s.doc, Text: s.text(), Pos: s.askAt(), Goals: g})
}

// TestScreens compares every page at three window sizes with the stored ones in
// testdata/screens. After a wanted change, run it with -update and read the diff.
func TestScreens(t *testing.T) {
	used := make(chan string, 1000)
	t.Run("sizes", func(t *testing.T) {
		for _, size := range sizes[:3] {
			t.Run(fmt.Sprintf("%dx%d", size[0], size[1]), func(t *testing.T) {
				t.Parallel()
				tour(t, size, used)
			})
		}
	})
	close(used)
	var names []string
	for n := range used {
		names = append(names, n)
	}
	stored, _ := filepath.Glob("testdata/screens/*.txt")
	for _, f := range stored {
		if !slices.Contains(names, filepath.Base(f)) && !t.Failed() {
			if *update {
				os.Remove(f)
			} else {
				t.Errorf("%s belongs to no page any more", f)
			}
		}
	}
}

func tour(t *testing.T, size [2]int, used chan<- string) {
	d := start(t, nil)
	d.a.w, d.a.h = size[0], size[1]
	look := func(name string) {
		t.Helper()
		d.wait(200 * time.Millisecond)
		name = fmt.Sprintf("%s-%d.txt", name, size[0])
		used <- name
		path, got := filepath.Join("testdata", "screens", name), d.text()
		if *update {
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
		want, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("%v (run with -update to store it)", err)
			return
		}
		if got != string(want) {
			t.Errorf("%s changed:\n%s", name, firstChange(string(want), got))
		}
	}

	d.wait(2 * time.Second)
	look("title-new")
	d.press("enter")
	d.wait(4 * time.Second)
	look("story")
	d.quiet().progressed(70)
	d.do(d.a.home())
	look("title")
	d.press("down", "enter")
	look("galaxy")
	d.do(d.a.home(newGalaxy(d.a), newSystem(d.a, d.a.Cat.Course("intro"), nil)))
	look("system")

	delete(d.a.St.Missions, tactics1)
	s := d.open(tactics1)
	d.lean(engine.Status{Doc: s.doc, Phase: engine.Warming})
	look("mission-warming")
	d.goals(s, "P : Prop\n⊢ P → P")
	look("mission")
	d.press("f1")
	look("hint-ask")
	d.press("enter")
	look("hint")
	d.press("esc", "f4")
	look("solution-ask")
	d.press("enter")
	look("solution")
	d.press("f3")
	r := d.a.top().(*replay)
	d.lean(engine.Traced{Doc: r.doc, Steps: []lean.TraceStep{
		{Line: r.skip + 1, Text: "intro h", Before: []string{"P : Prop\n⊢ P → P"}, After: []string{"P : Prop\nh : P\n⊢ P"}},
		{Line: r.skip + 2, Text: "exact h", Before: []string{"P : Prop\nh : P\n⊢ P"}},
	}})
	d.press("right")
	look("replay")
	d.press("esc", "f7", "right")
	look("pictures")
	d.press("esc", "f2")
	look("cards")
	d.press("esc", "f6")
	look("codex")
	d.press("esc", "ctrl+p")
	d.write("induc")
	look("palette")
	d.press("esc")
	d.do(d.a.home(&logbook{}))
	look("logbook")
	d.do(d.a.home(&settings{}))
	look("settings")
	d.press("?")
	look("help")
	d.do(d.a.home(newLab(d.a)))
	look("lab")
	d.do(d.a.home(newBlueprint(d.a, d.a.Cat.Mission("optimization/Minimax/von_neumann"))))
	look("blueprint")

	// A mistake, a rejected check and the win.
	s = d.open(tactics1)
	d.goals(s, "P : Prop\n⊢ P → P")
	d.write("exact P")
	at := s.askAt()
	fault := []lean.Diagnostic{{Severity: lean.Error, Start: lean.Pos{Line: at.Line, Col: at.Col - 1}, End: at,
		Message: "Type mismatch\n  P\nhas type\n  Prop\nof sort `Type` but is expected to have type\n  P → P\nof sort `Prop`"}}
	d.lean(engine.Report{Doc: s.doc, Text: s.text(), Items: fault})
	look("mistake")
	d.a.Lean.(*script).verdicts = []lean.Result{{Outcome: lean.Broken, Diagnostics: fault}}
	d.press("ctrl+s")
	look("rejected")
	d.press("ctrl+s")
	d.wait(4 * time.Second)
	look("reward")
	d.press("esc")
	s = d.open("optimization/Minimax/von_neumann")
	d.goals(s, "ι κ : Type u_1\ninst✝ : Fintype ι\nA : Matrix ι κ ℝ\n⊢ ∃ v, ∃ p ∈ stdSimplex ℝ ι, ∃ q ∈ stdSimplex ℝ κ, (∀ q' ∈ stdSimplex ℝ κ, p ⬝ᵥ A *ᵥ q' ≤ v) ∧ ∀ p' ∈ stdSimplex ℝ ι, v ≤ p' ⬝ᵥ A *ᵥ q")
	look("boss")
	d.a.St.Settings.PlainASCII = true
	look("boss-plain")
	d.do(d.a.home())
	look("title-plain")
}

// firstChange shows the rows around the first difference.
func firstChange(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := range max(len(w), len(g)) {
		row := func(s []string) string {
			if i < len(s) {
				return s[i]
			}
			return "(no row)"
		}
		if row(w) != row(g) {
			return fmt.Sprintf("row %d\n  was %s\n  now %s", i+1, row(w), row(g))
		}
	}
	return ""
}

// Every page can be reached and left again with the keyboard alone, and with
// the mouse alone.
func TestEveryPageByKeyAndMouse(t *testing.T) {
	home := []string{"galaxy", "codex", "cards", "blueprint", "lab", "logbook", "settings"}
	onMission := []struct{ key, page string }{
		{"f1", "confirm"}, {"f2", "cards"}, {"f3", "replay"}, {"f4", "confirm"}, {"f6", "codex"}, {"f7", "pictures"}, {"ctrl+r", "confirm"},
	}
	for _, mouse := range []bool{false, true} {
		t.Run(map[bool]string{false: "keys", true: "mouse"}[mouse], func(t *testing.T) {
			d := start(t, nil).quiet()
			d.a.w, d.a.h = 200, 50
			do := func(key string) {
				t.Helper()
				if mouse {
					d.click("key:" + key)
				} else {
					d.press(key)
				}
			}
			for i, page := range home {
				if mouse {
					d.click(tui.ID("menu", i+1))
				} else {
					d.press("home")
					for range i + 1 {
						d.press("down")
					}
					d.press("enter")
				}
				d.want(page)
				do("esc")
				d.want("title")
			}
			d.open(tactics1)
			for _, p := range onMission {
				do(p.key)
				d.want(p.page)
				do("esc")
				d.want("mission")
			}
			do("esc")
			d.want("system")
		})
	}
}
