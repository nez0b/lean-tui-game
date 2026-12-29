package game

import (
	"time"

	"leanvoyage/internal/curriculum"
)

// Achievement is a badge. Earned decides it from the save alone, so badges can
// be added later and are handed out for work already done.
type Achievement struct {
	ID, Name, How string
	Earned        func(*Stats) bool
}

// Stats is what achievements and the logbook look at.
type Stats struct {
	Solved, Perfect, Stars int
	Bosses, BossesTotal    int
	Checks                 int
	Streak, Longest        int
	Cards                  int
	Hour                   int  // of the latest solve
	Comeback               bool // three stars after an earlier try with help
	Units, Courses         map[string]bool
	PerfectUnits           int
}

// Stats sums up the save.
func (s *State) Stats(cat *curriculum.Catalog, now time.Time) *Stats {
	st := &Stats{Units: map[string]bool{}, Courses: map[string]bool{}, Streak: s.Streak(now), Longest: s.LongestStreak(), Cards: len(s.Cards), Hour: -1}
	var latest time.Time
	for _, c := range cat.Courses {
		for _, u := range c.Units {
			perfect := len(u.Missions) > 0
			for _, m := range u.Missions {
				r := s.Missions[m.Key()]
				if m.Boss {
					st.BossesTotal++
				}
				if r == nil || r.Stars == 0 {
					perfect = perfect && !m.Counts()
					if r != nil {
						st.Checks += r.Checks
					}
					continue
				}
				st.Checks += r.Checks
				st.Solved++
				st.Stars += r.Stars
				if r.Stars == 3 {
					st.Perfect++
				} else {
					perfect = false
				}
				if m.Boss {
					st.Bosses++
				}
				if r.Latest.After(latest) {
					latest, st.Hour = r.Latest, r.Latest.Hour()
				}
				st.Comeback = st.Comeback || r.Stars == 3 && r.Latest.After(r.First)
			}
			if p := s.UnitProgress(u); p.Total > 0 && p.Done == p.Total {
				st.Units[u.Key()] = true
				if perfect {
					st.PerfectUnits++
				}
			}
		}
		if p := s.CourseProgress(c); p.Total > 0 && p.Done == p.Total {
			st.Courses[c.ID] = true
		}
	}
	return st
}

// Achievements lists every badge in display order.
var Achievements = []Achievement{
	{"liftoff", "Liftoff", "Finish your first mission", func(s *Stats) bool { return s.Solved >= 1 }},
	{"ten", "Double Digits", "Finish 10 missions", func(s *Stats) bool { return s.Solved >= 10 }},
	{"fifty", "Half a Hundred", "Finish 50 missions", func(s *Stats) bool { return s.Solved >= 50 }},
	{"hundred", "Centurion", "Finish 100 missions", func(s *Stats) bool { return s.Solved >= 100 }},
	{"clean25", "Clean Hands", "Earn three stars on 25 missions", func(s *Stats) bool { return s.Perfect >= 25 }},
	{"constellation", "Constellation", "Collect 300 stars", func(s *Stats) bool { return s.Stars >= 300 }},
	{"flawless", "Flawless Landing", "Three stars on every mission of a planet", func(s *Stats) bool { return s.PerfectUnits >= 1 }},
	{"comeback", "Second Wind", "Return to a mission and earn three stars", func(s *Stats) bool { return s.Comeback }},
	{"boss", "Giant Slayer", "Beat a boss", func(s *Stats) bool { return s.Bosses >= 1 }},
	{"streak3", "Warm Engines", "Play 3 days in a row", func(s *Stats) bool { return s.Longest >= 3 }},
	{"streak7", "Steady Orbit", "Play 7 days in a row", func(s *Stats) bool { return s.Longest >= 7 }},
	{"streak30", "Perpetual Motion", "Play 30 days in a row", func(s *Stats) bool { return s.Longest >= 30 }},
	{"cards", "Toolbelt", "Study 20 tactic cards", func(s *Stats) bool { return s.Cards >= 20 }},
	{"night", "Night Shift", "Finish a mission between midnight and five", func(s *Stats) bool { return s.Hour >= 0 && s.Hour < 5 }},
	{"stubborn", "No Shortcuts", "Run 500 checks", func(s *Stats) bool { return s.Checks >= 500 }},
	{"tactics", "Move by Move", "Clear the Tactics planet", func(s *Stats) bool { return s.Units["intro/10_tactics"] }},
	{"intro", "Flight School", "Clear Introduction to Lean", func(s *Stats) bool { return s.Courses["intro"] }},
	{"nng", "Peano's Heir", "Clear the Natural Number Game", func(s *Stats) bool { return s.Courses["nng"] }},
	{"algebra", "Structure Mapper", "Clear Abstract Algebra", func(s *Stats) bool { return s.Courses["algebra"] }},
	{"analysis", "Gap Filler", "Clear Real Analysis", func(s *Stats) bool { return s.Courses["analysis"] }},
	{"berkeley", "Theory Lab", "Clear Lean for TCS", func(s *Stats) bool { return s.Courses["berkeley"] }},
	{"ogd", "No Regrets", "Prove the online gradient descent regret bound", func(s *Stats) bool { return s.Units["optimization/Regret"] }},
	{"minimax", "Saddle Up", "Prove von Neumann's minimax theorem", func(s *Stats) bool { return s.Units["optimization/Minimax"] }},
	{"endgame", "Journey's End", "Clear Online Learning & Optimization", func(s *Stats) bool { return s.Courses["optimization"] }},
}

// award hands out badges that have been earned and not yet given.
func (s *State) award(cat *curriculum.Catalog, now time.Time) []Achievement {
	st := s.Stats(cat, now)
	var out []Achievement
	for _, a := range Achievements {
		if _, have := s.Achievements[a.ID]; !have && a.Earned(st) {
			s.Achievements[a.ID] = now
			out = append(out, a)
		}
	}
	return out
}

// StudyCard notes that a tactic card was read to its last step.
func (s *State) StudyCard(cat *curriculum.Catalog, id string, now time.Time) []Achievement {
	s.Cards[id] = true
	return s.award(cat, now)
}
