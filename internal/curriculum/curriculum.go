// Package curriculum loads the courses and looks after the player's files.
package curriculum

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Pack is a group of courses sharing one Lean version.
type Pack struct {
	ID        string
	Dir       string
	Toolchain string
	Mathlib   bool // loading a file takes seconds, not milliseconds
}

type Course struct {
	ID, Title, Description     string
	Welcome, Guide, Conclusion string
	Pack                       *Pack
	Units                      []*Unit
	Main                       bool     // on the route to the endgame
	Axioms                     []string // axioms the course builds on
}

type Unit struct {
	ID, Title, Guide string
	Course           *Course
	Missions         []*Mission
	Index            int
}

// Key identifies a unit everywhere: "intro/10_tactics".
func (u *Unit) Key() string { return u.Course.ID + "/" + u.ID }

type Mission struct {
	Name, Title    string
	Unit           *Unit
	Index          int // within the unit
	Hint, MoreHint string
	Template       string
	Solution       string
	Tests          string
	Contracts      string
	ExpectedOutput *string
	Boss           bool
	Optional       bool // does not count towards unlocking
	Ungraded       bool // an open problem or similar: nothing to check against
	Unofficial     bool // the reference proof is ours, not the course's
	Deps           []string
	Credit         string
}

// Key identifies a mission everywhere: "intro/10_tactics/tactics1".
func (m *Mission) Key() string { return m.Unit.Key() + "/" + m.Name }

// Counts reports whether the mission counts towards finishing its unit.
func (m *Mission) Counts() bool { return !m.Optional && !m.Ungraded }

// Lesson is the explanation at the top of the mission.
func (m *Mission) Lesson() string { return InGame(Split(m.Template).Lesson) }

// Catalog is every course, in the order they are played.
type Catalog struct {
	Root     string
	Courses  []*Course
	missions map[string]*Mission
}

// route is the order of the galaxies; Main ones lead to the endgame.
var route = []struct {
	id   string
	main bool
}{{"intro", true}, {"nng", true}, {"algebra", false}, {"analysis", false}, {"berkeley", true}, {"optimization", true}}

// axioms are the rules a course postulates itself. The Number Game builds the
// natural numbers from these six; anything else a proof assumes is a cheat.
var axioms = map[string][]string{
	"nng": {"MyNat.add_zero", "MyNat.add_succ", "MyNat.mul_zero", "MyNat.mul_succ", "MyNat.pow_zero", "MyNat.pow_succ"},
}

// FindRoot locates the game's folder: VOYAGE_ROOT, or the nearest folder above
// the working directory or the program that holds the course packs.
func FindRoot() (string, error) {
	if dir := os.Getenv("VOYAGE_ROOT"); dir != "" {
		return dir, nil
	}
	var starts []string
	if wd, err := os.Getwd(); err == nil {
		starts = append(starts, wd)
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		starts = append(starts, filepath.Dir(exe))
	}
	for _, dir := range starts {
		for {
			if _, err := os.Stat(filepath.Join(dir, "packs", "core", "manifest.json")); err == nil {
				return dir, nil
			}
			up := filepath.Dir(dir)
			if up == dir {
				break
			}
			dir = up
		}
	}
	return "", errors.New("cannot find the course packs; run voyage from its own folder or set VOYAGE_ROOT")
}

// Load reads every pack's manifest under root.
func Load(root string) (*Catalog, error) {
	cat := &Catalog{Root: root, missions: map[string]*Mission{}}
	found := map[string]*Course{}
	paths, _ := filepath.Glob(filepath.Join(root, "packs", "*", "manifest.json"))
	if len(paths) == 0 {
		return nil, fmt.Errorf("no course packs under %s", root)
	}
	for _, path := range paths {
		if err := loadPack(path, found); err != nil {
			return nil, err
		}
	}
	for _, r := range route {
		c := found[r.id]
		if c == nil {
			continue
		}
		c.Main, c.Axioms = r.main, axioms[c.ID]
		cat.Courses = append(cat.Courses, c)
		delete(found, r.id)
		for _, u := range c.Units {
			for _, m := range u.Missions {
				cat.missions[m.Key()] = m
			}
		}
	}
	for id := range found {
		return nil, fmt.Errorf("course %q has no place on the route", id)
	}
	return cat, nil
}

func loadPack(path string, found map[string]*Course) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file struct {
		SchemaVersion int
		LeanToolchain string
		Courses       []struct {
			ID, Title, Description, Welcome, Guide, Conclusion string
			Units                                              []struct{ ID, Title, Guide string }
			Exercises                                          []struct {
				Unit, Name, Title, Hint              string
				MoreHint, ExpectedOutput             *string
				Source, Solution                     string
				Checks, Contracts                    string
				Boss, Optional, Ungraded, Unofficial bool
				Deps                                 []string
				Credit                               string
			}
		}
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if file.SchemaVersion != 1 {
		return fmt.Errorf("%s: manifest version %d is not supported", path, file.SchemaVersion)
	}
	dir := filepath.Dir(path)
	pack := &Pack{ID: filepath.Base(dir), Dir: dir, Toolchain: file.LeanToolchain}
	pack.Mathlib = pack.ID == "tcs"
	for _, fc := range file.Courses {
		c := &Course{ID: fc.ID, Title: fc.Title, Description: fc.Description, Pack: pack,
			Welcome: InGame(fc.Welcome), Guide: InGame(fc.Guide), Conclusion: InGame(fc.Conclusion)}
		units := map[string]*Unit{}
		for i, fu := range fc.Units {
			u := &Unit{ID: fu.ID, Title: fu.Title, Guide: InGame(fu.Guide), Course: c, Index: i}
			if u.Title == "" {
				u.Title = tidyName(fu.ID)
			}
			units[u.ID] = u
			c.Units = append(c.Units, u)
		}
		for _, fe := range fc.Exercises {
			u := units[fe.Unit]
			if u == nil {
				return fmt.Errorf("%s: exercise %s has unknown unit %q", path, fe.Name, fe.Unit)
			}
			m := &Mission{Name: fe.Name, Title: fe.Title, Unit: u, Index: len(u.Missions), Hint: InGame(fe.Hint),
				Template: fe.Source, Solution: fe.Solution, Tests: fe.Checks, Contracts: fe.Contracts, ExpectedOutput: fe.ExpectedOutput,
				Boss: fe.Boss || bosses[c.ID+"/"+u.ID+"/"+fe.Name], Optional: fe.Optional, Ungraded: fe.Ungraded, Unofficial: fe.Unofficial, Credit: fe.Credit}
			if fe.MoreHint != nil {
				m.MoreHint = InGame(*fe.MoreHint)
			}
			for _, d := range fe.Deps {
				m.Deps = append(m.Deps, c.ID+"/"+d)
			}
			if m.Title == "" {
				m.Title = lessonTitle(m.Template, fe.Name)
			}
			u.Missions = append(u.Missions, m)
		}
		found[c.ID] = c
	}
	return nil
}

// Mission finds a mission by key, or returns nil.
func (c *Catalog) Mission(key string) *Mission { return c.missions[key] }

// Course finds a course by id, or returns nil.
func (c *Catalog) Course(id string) *Course {
	for _, course := range c.Courses {
		if course.ID == id {
			return course
		}
	}
	return nil
}

// Missions lists every mission in playing order.
func (c *Catalog) Missions() []*Mission {
	var out []*Mission
	for _, course := range c.Courses {
		for _, u := range course.Units {
			out = append(out, u.Missions...)
		}
	}
	return out
}

var (
	numberPrefix = regexp.MustCompile(`^\d+_`)
	camel        = regexp.MustCompile(`([a-z])([A-Z])`)
	heading      = regexp.MustCompile(`(?m)^/- # (.+)$`)
	numbered     = regexp.MustCompile(`^[A-Za-z' ]+ \d+: `)
)

func tidyName(id string) string {
	s := camel.ReplaceAllString(numberPrefix.ReplaceAllString(id, ""), "$1 $2")
	s = strings.ReplaceAll(s, "_", " ")
	return strings.ToUpper(s[:1]) + s[1:]
}

// lessonTitle prefers the lesson's own heading: "Tactics 1: intro and exact"
// becomes "intro and exact".
func lessonTitle(src, name string) string {
	if m := heading.FindStringSubmatch(src); m != nil {
		t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[1]), "-/"))
		t = numbered.ReplaceAllString(t, "")
		return strings.ReplaceAll(t, "`", "")
	}
	return name
}

// bosses are the missions of the original courses that end a stretch of the
// journey. The Mathlib courses mark their own.
var bosses = map[string]bool{
	"intro/13_quiz/quiz1":                     true,
	"intro/19_quiz2/quiz2":                    true,
	"intro/26_final_quiz/quiz3":               true,
	"nng/Tutorial/twoaddtwo":                  true,
	"nng/Addition/add_right_comm":             true,
	"nng/Multiplication/mul_assoc":            true,
	"nng/Power/add_sq":                        true,
	"nng/Implication/two_add_two_ne_five":     true,
	"nng/LessOrEqual/le_two":                  true,
	"nng/AdvMultiplication/mul_right_eq_self": true,
	"algebra/Group/mul_inv_rev":               true,
	"algebra/Ring/neg_mul_neg":                true,
	"algebra/Field/mul_eq_zero":               true,
	"analysis/RatOrder/exists_between":        true,
	"analysis/Capstone/cauchy_seq_converges":  true,
	"analysis/Complete/complete":              true,
}
