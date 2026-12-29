package game

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"leanvoyage/internal/curriculum"
)

func catalog(t *testing.T) *curriculum.Catalog {
	t.Helper()
	c, err := curriculum.Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

var noon = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

func TestStarsAndRedo(t *testing.T) {
	cat, s := catalog(t), New()
	m := cat.Mission("intro/00_intro/intro1")
	s.TakeHint(m.Key(), 1)
	s.SeeSolution(m.Key())
	rw := s.Solve(cat, m, noon)
	if rw.Stars != 1 || !rw.First || rw.XP != 10 {
		t.Fatalf("after the solution: %+v", rw)
	}
	// Solving again without a restart changes nothing.
	if rw = s.Solve(cat, m, noon); rw.Stars != 1 || rw.XP != 0 || rw.First || rw.Improved {
		t.Fatalf("same attempt again: %+v", rw)
	}
	s.Restart(m.Key())
	if got := s.Record(m.Key()).Stars; got != 1 {
		t.Fatalf("a restart must keep the best result, got %d", got)
	}
	rw = s.Solve(cat, m, noon.Add(time.Minute))
	if rw.Stars != 3 || rw.XP != 20 || !rw.Improved || rw.First {
		t.Fatalf("clean redo: %+v", rw)
	}
	// Reading on after success is free.
	s.TakeHint(m.Key(), 2)
	s.SeeSolution(m.Key())
	if StarsFor(s.Record(m.Key())) != 3 {
		t.Error("help after solving must not cost stars")
	}
	// A worse replay never takes anything away.
	s.Restart(m.Key())
	s.SeeSolution(m.Key())
	if rw = s.Solve(cat, m, noon); rw.Stars != 1 || rw.XP != 0 || s.Record(m.Key()).Stars != 3 {
		t.Fatalf("worse replay: %+v", rw)
	}
}

func TestUnlockRule(t *testing.T) {
	for _, c := range []struct {
		done, total int
		want        bool
	}{{0, 0, true}, {0, 1, false}, {1, 1, true}, {2, 3, false}, {3, 3, true}, {2, 4, false}, {3, 4, true}, {6, 10, false}, {7, 10, true}} {
		if got := UnitUnlocked(c.done, c.total, false); got != c.want {
			t.Errorf("%d of %d: %v", c.done, c.total, got)
		}
	}
}

func TestLocksFollowTheRoute(t *testing.T) {
	cat, s := catalog(t), New()
	intro, nng, algebra := cat.Course("intro"), cat.Course("nng"), cat.Course("algebra")
	if !s.UnitOpen(cat, intro.Units[0]) || s.UnitOpen(cat, intro.Units[1]) || s.UnitOpen(cat, nng.Units[0]) {
		t.Fatal("a new game opens exactly the first planet")
	}
	var rw Reward
	for _, m := range intro.Units[0].Missions {
		rw = s.Solve(cat, m, noon)
	}
	if !rw.UnitDone || len(rw.Opened) != 1 || rw.Opened[0] != intro.Units[1] {
		t.Fatalf("finishing the first planet: %+v", rw)
	}
	all := 0
	for _, u := range intro.Units {
		for _, m := range u.Missions {
			if 10*all < 7*65 {
				s.Solve(cat, m, noon)
				all++
			}
		}
	}
	if ok, _ := s.CourseOpen(cat, nng); !ok {
		t.Error("70% of the intro should open the Number Game")
	}
	if ok, prev := s.CourseOpen(cat, algebra); ok || prev != nng {
		t.Error("algebra waits for the Number Game")
	}
	s.Settings.NoLocks = true
	for _, c := range cat.Courses {
		for _, u := range c.Units {
			if !s.UnitOpen(cat, u) {
				t.Errorf("%s closed although locks are off", u.Key())
			}
		}
	}
}

func TestEverythingCanBeFinished(t *testing.T) {
	cat, s := catalog(t), New()
	n := 0
	for m := s.Next(cat); m != nil; m = s.Next(cat) {
		if !s.UnitOpen(cat, m.Unit) {
			t.Fatalf("sent to a locked planet: %s", m.Key())
		}
		s.Solve(cat, m, noon)
		if n++; n > 2000 {
			t.Fatal("going round in circles")
		}
	}
	for _, c := range cat.Courses {
		if p := s.CourseProgress(c); p.Done != p.Total {
			t.Errorf("%s stuck at %d of %d", c.ID, p.Done, p.Total)
		}
	}
	level, _, _ := Level(s.XP())
	t.Logf("%d missions, %d XP, level %d (%s)", n, s.XP(), level, Rank(level))
}

func TestStreakAcrossMidnightAndZones(t *testing.T) {
	cat := catalog(t)
	m := cat.Mission("intro/00_intro/intro1")
	ny, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skip(err)
	}
	tokyo, _ := time.LoadLocation("Asia/Tokyo")
	at := func(z *time.Location, mo, d, h int) time.Time {
		return time.Date(2026, time.Month(mo), d, h, 30, 0, 0, z)
	}
	cases := []struct {
		name  string
		plays []time.Time
		now   time.Time
		want  int
	}{
		{"none", nil, noon, 0},
		{"minutes apart over midnight", []time.Time{at(ny, 3, 1, 23), at(ny, 3, 2, 0)}, at(ny, 3, 2, 1), 2},
		{"twice in a day", []time.Time{at(ny, 3, 1, 9), at(ny, 3, 1, 22)}, at(ny, 3, 1, 23), 1},
		{"alive until tomorrow ends", []time.Time{at(ny, 3, 1, 9), at(ny, 3, 2, 9)}, at(ny, 3, 3, 23), 2},
		{"broken after a gap", []time.Time{at(ny, 3, 1, 9), at(ny, 3, 2, 9)}, at(ny, 3, 4, 0), 0},
		{"restarts at one", []time.Time{at(ny, 3, 1, 9), at(ny, 3, 4, 9)}, at(ny, 3, 4, 10), 1},
		{"over the clock change", []time.Time{at(ny, 3, 7, 9), at(ny, 3, 8, 9), at(ny, 3, 9, 9)}, at(ny, 3, 9, 10), 3},
		{"flying west", []time.Time{at(tokyo, 3, 2, 8), at(ny, 3, 1, 20)}, at(ny, 3, 1, 21), 1},
		{"over new year", []time.Time{time.Date(2026, 12, 31, 9, 0, 0, 0, ny), time.Date(2027, 1, 1, 9, 0, 0, 0, ny)}, time.Date(2027, 1, 1, 10, 0, 0, 0, ny), 2},
	}
	for _, c := range cases {
		s := New()
		for _, p := range c.plays {
			s.Solve(cat, m, p)
		}
		if got := s.Streak(c.now); got != c.want {
			t.Errorf("%s: %d, want %d (%v)", c.name, got, c.want, s.Days)
		}
	}
}

func TestLevels(t *testing.T) {
	for _, c := range []struct{ xp, level, into, need int }{{0, 1, 0, 60}, {59, 1, 59, 60}, {60, 2, 0, 120}, {180, 3, 0, 180}} {
		if l, i, n := Level(c.xp); l != c.level || i != c.into || n != c.need {
			t.Errorf("%d xp: level %d, %d of %d", c.xp, l, i, n)
		}
	}
	if Rank(1) != "Cadet" || Rank(5) != "Pilot" || Rank(99) != "Theorem Keeper" {
		t.Error("ranks")
	}
}

func TestSaveSurvivesDamage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "save", "voyage.json")
	s, note, err := LoadState(path)
	if err != nil || note != "" || len(s.Missions) != 0 {
		t.Fatalf("fresh start: %v %q", err, note)
	}
	s.Record("a/b/c").Stars = 2
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	s.Record("a/b/c").Stars = 3
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	if s, _, err = LoadState(path); err != nil || s.Record("a/b/c").Stars != 3 {
		t.Fatalf("round trip: %v", err)
	}
	for i, bad := range []string{"{\"version\":1,\"miss", "", "[]", "{}"} {
		_ = os.WriteFile(path, []byte(bad), 0o644)
		s, note, err = LoadState(path)
		if err != nil || note == "" || s.Record("a/b/c").Stars != 2 {
			t.Fatalf("damage %d should fall back to the backup: %v %q", i, err, note)
		}
		if kept, _ := filepath.Glob(path + ".damaged-*"); len(kept) == 0 {
			t.Fatal("the damaged file must be kept")
		}
	}
	_ = os.WriteFile(path, []byte(`{"version":1,"missions":null,"seen":null,"cards":null,"achievements":null}`), 0o644)
	if s, _, err = LoadState(path); err != nil {
		t.Fatal(err)
	}
	s.Record("x").Stars, s.Seen["x"], s.Cards["x"], s.Achievements["x"] = 1, true, true, noon
	future := []byte(fmt.Sprintf(`{"version":%d}`, saveVersion+1))
	_ = os.WriteFile(path, future, 0o644)
	if _, _, err = LoadState(path); err != ErrNewer {
		t.Fatalf("a newer save must be refused, got %v", err)
	}
	if raw, _ := os.ReadFile(path); string(raw) != string(future) {
		t.Fatal("a newer save must be left alone")
	}
}

func TestAchievements(t *testing.T) {
	cat, s := catalog(t), New()
	ids := map[string]bool{}
	for _, a := range Achievements {
		if ids[a.ID] {
			t.Errorf("duplicate achievement %s", a.ID)
		}
		ids[a.ID] = true
	}
	rw := s.Solve(cat, cat.Mission("intro/00_intro/intro1"), noon)
	if len(rw.Achievements) != 1 || rw.Achievements[0].ID != "liftoff" {
		t.Fatalf("first solve: %+v", rw.Achievements)
	}
	if rw = s.Solve(cat, cat.Mission("intro/00_intro/intro2"), noon); len(rw.Achievements) != 0 {
		t.Fatalf("badges are given once: %+v", rw.Achievements)
	}
	rw = s.Solve(cat, cat.Mission("intro/00_intro/intro3"), time.Date(2026, 3, 11, 2, 0, 0, 0, time.UTC))
	got := map[string]bool{}
	for _, a := range rw.Achievements {
		got[a.ID] = true
	}
	if !got["flawless"] || !got["night"] {
		t.Errorf("want flawless and night, got %v", got)
	}
}
