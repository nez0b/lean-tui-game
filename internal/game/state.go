package game

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"leanvoyage/internal/curriculum"
)

const saveVersion = 1

// Record is what the game remembers about one mission.
type Record struct {
	Stars  int       `json:"stars"` // best result so far; 0 means unsolved
	XP     int       `json:"xp"`    // points paid out so far
	Checks int       `json:"checks"`
	First  time.Time `json:"first,omitzero"`
	Latest time.Time `json:"latest,omitzero"`

	// The current attempt, cleared by Restart.
	Hints       int  `json:"hints,omitempty"` // 0, 1 or 2 shown
	SawSolution bool `json:"sawSolution,omitempty"`
	Solved      bool `json:"solved,omitempty"` // help after this is free
}

// Settings are the player's choices.
type Settings struct {
	NoLocks       bool   `json:"noLocks"`
	Theme         string `json:"theme"`
	ReducedMotion bool   `json:"reducedMotion"`
	PlainASCII    bool   `json:"plainASCII"`
	SkipStory     bool   `json:"skipStory"`
}

// State is the save file.
type State struct {
	Version      int                  `json:"version"`
	Missions     map[string]*Record   `json:"missions"`
	Days         []string             `json:"days"` // dates with a solve, in order
	Achievements map[string]time.Time `json:"achievements"`
	Seen         map[string]bool      `json:"seen"` // story already told
	Last         string               `json:"last"`
	Settings     Settings             `json:"settings"`
	Cards        map[string]bool      `json:"cards"` // tactic cards studied
}

// New is a fresh start.
func New() *State {
	return &State{Version: saveVersion, Missions: map[string]*Record{}, Achievements: map[string]time.Time{}, Seen: map[string]bool{}, Cards: map[string]bool{}}
}

// SavePath is where progress is kept.
func SavePath(root string) string { return filepath.Join(root, "save", "voyage.json") }

// ErrNewer means the save was written by a later version of the game.
var ErrNewer = errors.New("this save file comes from a newer version of the game")

// LoadState reads the save. A damaged file is set aside and the backup is
// used; note tells the player when that happened.
func LoadState(path string) (s *State, note string, err error) {
	s, err = readState(path)
	switch {
	case err == nil:
		return s, "", nil
	case errors.Is(err, fs.ErrNotExist):
		if b, berr := readState(path + ".bak"); berr == nil {
			return b, "The save file was missing, so I used the backup.", nil
		}
		return New(), "", nil
	case errors.Is(err, ErrNewer):
		return nil, "", err
	}
	var syntax *json.SyntaxError
	var kind *json.UnmarshalTypeError
	if !errors.As(err, &syntax) && !errors.As(err, &kind) && !errors.Is(err, errDamaged) {
		return nil, "", err // cannot be read at all: do not touch it
	}
	aside := fmt.Sprintf("%s.damaged-%s", path, time.Now().Format("20060102-150405"))
	if rerr := os.Rename(path, aside); rerr != nil {
		return nil, "", rerr
	}
	if b, berr := readState(path + ".bak"); berr == nil {
		return b, "The save file was damaged, so I used the backup. The damaged file is kept as " + filepath.Base(aside) + ".", nil
	}
	return New(), "The save file was damaged and there is no backup, so progress starts again. The damaged file is kept as " + filepath.Base(aside) + ".", nil
}

var errDamaged = errors.New("not a save file")

func readState(path string) (*State, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := New()
	s.Version = 0
	if err := json.Unmarshal(raw, s); err != nil {
		return nil, err
	}
	if s.Version > saveVersion {
		return nil, ErrNewer
	}
	if s.Version < 1 {
		return nil, errDamaged
	}
	fresh := New() // "null" in the file must not leave a nil map behind
	if s.Missions == nil {
		s.Missions = fresh.Missions
	}
	for k, r := range s.Missions {
		if r == nil {
			delete(s.Missions, k)
		}
	}
	if s.Achievements == nil {
		s.Achievements = fresh.Achievements
	}
	if s.Seen == nil {
		s.Seen = fresh.Seen
	}
	if s.Cards == nil {
		s.Cards = fresh.Cards
	}
	return s, nil
}

// Save writes the state, keeping the previous file as a backup.
func (s *State) Save(path string) error {
	raw, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(path); err == nil && json.Valid(old) {
		if err := curriculum.WriteFile(path+".bak", old); err != nil {
			return err
		}
	}
	return curriculum.WriteFile(path, append(raw, '\n'))
}

// Record returns the mission's record, creating it if needed.
func (s *State) Record(key string) *Record {
	r := s.Missions[key]
	if r == nil {
		r = &Record{}
		s.Missions[key] = r
	}
	return r
}

// TakeHint notes that a hint of this strength was shown. It is free once the
// mission is solved.
func (s *State) TakeHint(key string, strength int) {
	if r := s.Record(key); !r.Solved {
		r.Hints = max(r.Hints, strength)
	}
}

// SeeSolution notes that the reference answer was shown.
func (s *State) SeeSolution(key string) {
	if r := s.Record(key); !r.Solved {
		r.SawSolution = true
	}
}

// Restart begins a new attempt that can earn all three stars again. The best
// result so far is kept.
func (s *State) Restart(key string) {
	r := s.Record(key)
	r.Hints, r.SawSolution, r.Solved = 0, false, false
}

// Reward is what a solve brought.
type Reward struct {
	Stars        int
	Improved     bool // better than before, or the first time
	First        bool
	XP           int
	LevelBefore  int
	LevelAfter   int
	Achievements []Achievement
	UnitDone     bool // this solve finished the unit
	CourseDone   bool
	Opened       []*curriculum.Unit // planets that just became reachable
}

// Solve records a passed check.
func (s *State) Solve(cat *curriculum.Catalog, m *curriculum.Mission, now time.Time) Reward {
	unitBefore, courseBefore := s.UnitProgress(m.Unit), s.CourseProgress(m.Unit.Course)
	wasOpen := map[*curriculum.Unit]bool{}
	for _, c := range cat.Courses {
		for _, u := range c.Units {
			wasOpen[u] = s.UnitOpen(cat, u)
		}
	}
	r := s.Record(m.Key())
	rw := Reward{Stars: StarsFor(r), First: r.Stars == 0}
	rw.LevelBefore, _, _ = Level(s.XP())
	r.Solved, r.Latest = true, now
	if rw.First {
		r.First = now
	}
	s.markDay(now)
	s.Last = m.Key()
	if rw.Stars > r.Stars {
		rw.Improved = true
		r.Stars = rw.Stars
		galaxy := 0
		for i, c := range cat.Courses {
			if c == m.Unit.Course {
				galaxy = i
			}
		}
		if xp := XPFor(Solve{Stars: r.Stars, Boss: m.Boss, Galaxy: galaxy, Streak: s.Streak(now)}); xp > r.XP {
			rw.XP = xp - r.XP
			r.XP = xp
		}
	}
	unitNow, courseNow := s.UnitProgress(m.Unit), s.CourseProgress(m.Unit.Course)
	rw.UnitDone = unitNow.Done == unitNow.Total && unitBefore.Done < unitBefore.Total
	rw.CourseDone = courseNow.Done == courseNow.Total && courseBefore.Done < courseBefore.Total
	for _, c := range cat.Courses {
		for _, u := range c.Units {
			if !wasOpen[u] && s.UnitOpen(cat, u) {
				rw.Opened = append(rw.Opened, u)
			}
		}
	}
	rw.Achievements = s.award(cat, now)
	rw.LevelAfter, _, _ = Level(s.XP())
	return rw
}

// XP is the total so far.
func (s *State) XP() int {
	n := 0
	for _, r := range s.Missions {
		n += r.XP
	}
	return n
}

const dayFormat = "2006-01-02"

func (s *State) markDay(now time.Time) {
	today := now.Format(dayFormat)
	// After flying west the local date can go back; it still counts as the
	// same day of play.
	if n := len(s.Days); n == 0 || s.Days[n-1] < today {
		s.Days = append(s.Days, today)
	}
}

// Streak counts days in a row up to today. It survives until the end of the
// day after the last solve.
func (s *State) Streak(now time.Time) int {
	n := len(s.Days)
	if n == 0 {
		return 0
	}
	// Whole days in UTC, so that daylight saving cannot shorten one.
	day := func(text string) time.Time { t, _ := time.Parse(dayFormat, text); return t }
	if day(now.Format(dayFormat)).Sub(day(s.Days[n-1])) > 24*time.Hour {
		return 0
	}
	streak := 1
	for i := n - 1; i > 0 && day(s.Days[i]).Sub(day(s.Days[i-1])) == 24*time.Hour; i-- {
		streak++
	}
	return streak
}

// LongestStreak is the best run ever.
func (s *State) LongestStreak() int {
	best, run := 0, 0
	var prev time.Time
	for _, d := range s.Days {
		t, _ := time.Parse(dayFormat, d)
		if run > 0 && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		prev, best = t, max(best, run)
	}
	return best
}
