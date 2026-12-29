package game

import "leanvoyage/internal/curriculum"

// UnitUnlocked decides whether a unit opens, given how far the unit before it
// has come. done and total count its missions without the optional ones.
//
// This is one of two places meant to be shaped by you (the other is XPFor).
// Things to weigh: rounding decides how small units feel, since 70% of 3
// missions is 2.1 (this version asks for all 3; rounding down would ask for 2).
// Requiring bossDone would turn bosses into gates instead of landmarks.
func UnitUnlocked(done, total int, bossDone bool) bool {
	return 10*done >= 7*total
}

// Progress counts finished missions.
type Progress struct {
	Done, Total int
	Stars       int
	BossDone    bool // every boss is beaten, or there is none
}

func (p *Progress) add(s *State, m *curriculum.Mission) {
	r := s.Missions[m.Key()]
	solved := r != nil && r.Stars > 0
	if r != nil {
		p.Stars += r.Stars
	}
	if m.Boss && !solved {
		p.BossDone = false
	}
	if m.Counts() {
		p.Total++
		if solved {
			p.Done++
		}
	}
}

// UnitProgress sums up one unit.
func (s *State) UnitProgress(u *curriculum.Unit) Progress {
	p := Progress{BossDone: true}
	for _, m := range u.Missions {
		p.add(s, m)
	}
	return p
}

// CourseProgress sums up a whole course.
func (s *State) CourseProgress(c *curriculum.Course) Progress {
	p := Progress{BossDone: true}
	for _, u := range c.Units {
		for _, m := range u.Missions {
			p.add(s, m)
		}
	}
	return p
}

// before is the course that must come first: the previous one on the main
// route. Side courses hang off the main course just before them.
func before(cat *curriculum.Catalog, c *curriculum.Course) *curriculum.Course {
	var prev *curriculum.Course
	for _, x := range cat.Courses {
		if x == c {
			return prev
		}
		if x.Main {
			prev = x
		}
	}
	return prev
}

// CourseOpen reports whether a galaxy can be entered, and if not, which one
// must be explored first.
func (s *State) CourseOpen(cat *curriculum.Catalog, c *curriculum.Course) (bool, *curriculum.Course) {
	prev := before(cat, c)
	if prev == nil || s.Settings.NoLocks {
		return true, prev
	}
	p := s.CourseProgress(prev)
	return UnitUnlocked(p.Done, p.Total, p.BossDone), prev
}

// UnitOpen reports whether a planet can be landed on. A unit where something
// was already solved never closes again.
func (s *State) UnitOpen(cat *curriculum.Catalog, u *curriculum.Unit) bool {
	if s.Settings.NoLocks {
		return true
	}
	for _, m := range u.Missions {
		if r := s.Missions[m.Key()]; r != nil && r.Stars > 0 {
			return true
		}
	}
	if open, _ := s.CourseOpen(cat, u.Course); !open {
		return false
	}
	if u.Index == 0 {
		return true
	}
	p := s.UnitProgress(u.Course.Units[u.Index-1])
	return UnitUnlocked(p.Done, p.Total, p.BossDone)
}

// Next suggests where to go: the first unsolved mission after the last one
// played, or the first unsolved one on the main route.
func (s *State) Next(cat *curriculum.Catalog) *curriculum.Mission {
	fits := func(m *curriculum.Mission) bool {
		r := s.Missions[m.Key()]
		return m.Counts() && (r == nil || r.Stars == 0) && s.UnitOpen(cat, m.Unit)
	}
	if last := cat.Mission(s.Last); last != nil {
		if fits(last) {
			return last
		}
		passed := false
		for _, u := range last.Unit.Course.Units {
			for _, m := range u.Missions {
				if passed && fits(m) {
					return m
				}
				passed = passed || m == last
			}
		}
	}
	for _, main := range []bool{true, false} {
		for _, m := range cat.Missions() {
			if m.Unit.Course.Main == main && fits(m) {
				return m
			}
		}
	}
	return nil
}
