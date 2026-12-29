// Package game holds the rules: stars, experience, unlocking, streaks and
// achievements, and the save file that remembers them.
package game

// Solve describes a finished mission for scoring.
type Solve struct {
	Stars  int  // 1 to 3
	Boss   bool // ends a stretch of the journey
	Galaxy int  // position of the course on the route, from 0
	Streak int  // days played in a row, today included
}

// XPFor turns a solve into experience points.
//
// This is one of two places meant to be shaped by you (the other is
// UnitUnlocked). Things to weigh: should stars matter more than difficulty?
// Should a long streak speed you up, or only decorate the logbook? A mission
// that is solved again pays only the difference to its best result so far, so
// the streak bonus also decides whether replaying old missions is worth it.
func XPFor(s Solve) int {
	xp := 10 * s.Stars
	xp += 5 * s.Galaxy
	if s.Boss {
		xp *= 3
	}
	bonus := min(s.Streak-1, 5) // ten percent a day, at most fifty
	return xp + xp*max(bonus, 0)/10
}

// StarsFor rates the current attempt: three without help, two with a hint, one
// after reading the solution.
func StarsFor(r *Record) int {
	switch {
	case r.SawSolution:
		return 1
	case r.Hints > 0:
		return 2
	}
	return 3
}

// Level is the player's level and progress towards the next one. Each level
// takes 60 points more than the one before.
func Level(xp int) (level, into, need int) {
	level, need = 1, 60
	for xp >= need {
		xp -= need
		level++
		need += 60
	}
	return level, xp, need
}

var ranks = []struct {
	level int
	name  string
}{{1, "Cadet"}, {3, "Pilot"}, {6, "Navigator"}, {9, "Pathfinder"}, {12, "Trailblazer"}, {15, "Star Reader"}, {18, "Luminary"}, {21, "Theorem Keeper"}}

// Rank names a level.
func Rank(level int) string {
	name := ranks[0].name
	for _, r := range ranks {
		if level >= r.level {
			name = r.name
		}
	}
	return name
}
