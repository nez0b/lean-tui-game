package app

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/tui"
)

// lab lists the player's own files.
type lab struct {
	list
	files []labFile
}

type labFile struct {
	path string
	pack *curriculum.Pack
	time time.Time
}

func (f labFile) name() string { return strings.TrimSuffix(filepath.Base(f.path), ".lean") }

const (
	labMathlib = "import Mathlib\n\nopen Finset\n\n/-! Your own page. Goals are live, ctrl+s saves. -/\n\ntheorem first (a b : ℝ) : 2 * (a * b) ≤ a ^ 2 + b ^ 2 := by\n  sorry\n"
	labPlain   = "/-! Your own page, plain Lean without Mathlib. Goals are live, ctrl+s saves. -/\n\ntheorem first (p q : Prop) (hp : p) (hq : q) : p ∧ q := by\n  sorry\n"
)

func (a *App) packs() (plain, mathlib *curriculum.Pack) {
	for _, c := range a.Cat.Courses {
		if c.Pack.Mathlib {
			mathlib = c.Pack
		} else {
			plain = c.Pack
		}
	}
	return
}

func labDir(p *curriculum.Pack) string { return filepath.Join(p.Dir, "workspace", "lab") }

func newLab(a *App) *lab { return &lab{} }

func (s *lab) Name(*App) string { return "Lab" }
func (s *lab) Hints(*App) []Hint {
	return []Hint{{"up", "Choose"}, {"enter", "Open"}, {"r", "Rename"}, {"d", "Delete"}, {"esc", "Back"}}
}

func (s *lab) Enter(a *App) tea.Cmd {
	a.Lean.Rest()
	s.files = nil
	plain, mathlib := a.packs()
	for _, p := range []*curriculum.Pack{mathlib, plain} {
		if p == nil {
			continue
		}
		found, _ := filepath.Glob(filepath.Join(labDir(p), "*.lean"))
		for _, f := range found {
			if info, err := os.Stat(f); err == nil {
				s.files = append(s.files, labFile{f, p, info.ModTime()})
			}
		}
	}
	sort.Slice(s.files, func(i, j int) bool { return s.files[i].time.After(s.files[j].time) })
	return nil
}

func (s *lab) options(a *App) []string {
	out := []string{}
	plain, mathlib := a.packs()
	if mathlib != nil {
		out = append(out, "New page with Mathlib")
	}
	if plain != nil {
		out = append(out, "New page, plain Lean")
	}
	return out
}

func (s *lab) Update(a *App, msg any) tea.Cmd {
	n := len(s.options(a))
	total := n + len(s.files)
	open := func(i int) tea.Cmd {
		if i >= n {
			return a.push(newLabPage(a, s.files[i-n]))
		}
		plain, mathlib := a.packs()
		p, text := plain, labPlain
		if strings.Contains(s.options(a)[i], "Mathlib") {
			p, text = mathlib, labMathlib
		}
		return a.push(&ask{heading: "Name the page", act: func(a *App, name string) tea.Cmd {
			f := labFile{path: filepath.Join(labDir(p), name+".lean"), pack: p}
			if _, err := os.Stat(f.path); err == nil {
				a.say("There is already a page called "+name+".", art.Worried)
				return a.enter()
			}
			if err := curriculum.WriteFile(f.path, []byte(text)); err != nil {
				a.say("Could not write the page: "+err.Error(), art.Worried)
				return a.enter()
			}
			return a.push(newLabPage(a, f))
		}})
	}
	switch msg := msg.(type) {
	case Key:
		if s.key(msg.Name, total, 8) {
			return nil
		}
		switch msg.Name {
		case "enter", "right":
			return open(s.at)
		case "esc", "backspace", "left":
			return a.pop()
		case "r":
			if s.at >= n {
				f := s.files[s.at-n]
				return a.push(&ask{heading: "New name", text: f.name(), act: func(a *App, name string) tea.Cmd {
					to := filepath.Join(filepath.Dir(f.path), name+".lean")
					if _, err := os.Stat(to); err == nil && to != f.path {
						a.say("There is already a page called "+name+".", art.Worried)
					} else if err := os.Rename(f.path, to); err != nil {
						a.say("Could not rename: "+err.Error(), art.Worried)
					}
					return a.enter()
				}})
			}
		case "d", "delete":
			if s.at >= n {
				f := s.files[s.at-n]
				return a.push(&confirm{heading: "Delete " + f.name() + "?", text: "The page is removed from disk. This cannot be undone.", yes: "Delete", no: "Keep",
					buttons: buttons{at: 1}, act: func(a *App) tea.Cmd {
						if err := os.Remove(f.path); err != nil {
							a.say("Could not delete: "+err.Error(), art.Worried)
						}
						return a.enter()
					}})
			}
		}
	case Click:
		if kind, i := tui.ParseID(msg.ID); kind == "file" && i < total && !msg.Drag {
			if s.at == i || i < n {
				s.at = i
				return open(i)
			}
			s.at = i
		}
	case Wheel:
		s.move(sign(msg.By), total)
	}
	return nil
}

func (s *lab) Draw(a *App, c *tui.Canvas) {
	th := a.th
	art.Sky(c, th, a.scene(), 41)
	w := min(c.W()-4, 84)
	box := a.panel(c.Sub((c.W()-w)/2, 1, w, c.H()-2), "Lab", true)
	for i, l := range tui.WrapText("State your own theorems here. Pages stay on disk between visits, and Lean shows live goals as you type.", box.W()-2) {
		box.Draw(1, i, l, tui.FG(th.Dim))
	}
	opts := s.options(a)
	total := len(opts) + len(s.files)
	y0, h := 3, box.H()-3
	top := s.view(total, h)
	for i := top; i < min(top+h, total); i++ {
		row := box.Sub(0, y0+i-top, box.W()-1, 1)
		id := tui.ID("file", i)
		style := tui.FG(th.Text)
		if i == s.at {
			row.Fill(tui.Mix(th.Raised, th.Accent, 0.22))
			style = tui.FG(th.Bright).With(tui.Bold)
		} else if a.hover == id {
			row.Fill(th.Raised)
		}
		if i < len(opts) {
			row.Draw(1, 0, "+", tui.FG(th.Good).With(tui.Bold))
			row.Draw(3, 0, opts[i], style)
		} else {
			f := s.files[i-len(opts)]
			row.Draw(1, 0, "·", tui.FG(th.Accent))
			kind := "plain Lean"
			if f.pack.Mathlib {
				kind = "Mathlib"
			}
			note := kind + "   " + f.time.Format("2 Jan 15:04")
			row.PutRight(1, 0, note, tui.FG(th.Dim))
			row.PutFit(3, 0, row.W()-tui.Width(note)-6, f.name(), style)
		}
		row.Mark(id, 0, 0, row.W(), 1)
	}
	box.Scrollbar(box.W()-1, y0, h, top, total, tui.FG(th.Dim), tui.FG(th.Border))
}

// ask reads a short name.
type ask struct {
	heading, text string
	act           func(a *App, name string) tea.Cmd
}

var plainName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9 _-]{0,40}$`)

func (s *ask) Name(*App) string     { return s.heading }
func (s *ask) Typing() bool         { return true }
func (s *ask) Hints(*App) []Hint    { return []Hint{{"enter", "OK"}, {"esc", "Cancel"}} }
func (s *ask) Size(*App) (int, int) { return 56, 6 }
func (s *ask) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "esc", "ctrl+c":
			return a.pop()
		case "enter":
			name := strings.TrimSpace(s.text)
			if !plainName.MatchString(name) {
				return nil
			}
			a.drop()
			return s.act(a, name)
		case "backspace":
			if r := []rune(s.text); len(r) > 0 {
				s.text = string(r[:len(r)-1])
			}
		case "ctrl+u":
			s.text = ""
		default:
			s.text += msg.Text
		}
	case Paste:
		s.text += strings.ReplaceAll(msg.Text, "\n", " ")
	}
	if r := []rune(s.text); len(r) > 41 {
		s.text = string(r[:41])
	}
	return nil
}

func (s *ask) Draw(a *App, c *tui.Canvas) {
	th := a.th
	box := a.panel(c, s.heading, true)
	line := box.Sub(1, 1, box.W()-2, 1)
	line.Fill(th.Raised)
	a.showCursor(line, line.Draw(1, 0, s.text, tui.FG(th.Bright)), 0)
	if t := strings.TrimSpace(s.text); t != "" && !plainName.MatchString(t) {
		box.PutFit(1, 3, box.W()-2, "Letters, digits, spaces, - and _ only.", tui.FG(th.Warn))
	} else {
		box.Draw(1, 3, "For example: hedge attempt", tui.FG(th.Dim))
	}
}

// labPage is one of the player's own files with live goals.
type labPage struct {
	bench
	file    labFile
	disk    string
	written int
	touched float64
	onGoal  bool
}

func newLabPage(a *App, f labFile) *labPage {
	raw, err := os.ReadFile(f.path)
	if err != nil {
		a.say("Could not read the page: "+err.Error(), art.Worried)
	}
	s := &labPage{file: f, disk: string(raw), bench: newBench(f.pack, "lab:"+f.path, "", string(raw))}
	s.written = s.ed.Version()
	s.nextHole()
	return s
}

func (s *labPage) Name(*App) string { return s.file.name() }
func (s *labPage) Typing() bool     { return !s.onGoal }
func (s *labPage) Calm() bool       { return true }
func (s *labPage) Hints(*App) []Hint {
	return []Hint{{"ctrl+s", "Save"}, {"f2", "Cards"}, {"f3", "Replay"}, {"f5", "Switch pane"}, {"ctrl+n", "Next sorry"}, {"ctrl+e", "Editor"}, {"esc", "Back"}}
}

func (s *labPage) Enter(a *App) tea.Cmd { s.sent = false; s.sync(a); return nil }
func (s *labPage) Leave(a *App)         { s.save(a) }

func (s *labPage) save(a *App) bool {
	text := s.text()
	if text != s.disk {
		if err := curriculum.WriteFile(s.file.path, []byte(text)); err != nil {
			a.say("Could not save the page: "+err.Error(), art.Worried)
			return false
		}
		s.disk = text
	}
	s.written = s.ed.Version()
	return true
}

func (s *labPage) reload(a *App) {
	raw, err := os.ReadFile(s.file.path)
	if err != nil || string(raw) == s.disk {
		return
	}
	cur := s.ed.Cursor()
	s.disk = string(raw)
	s.bench = newBench(s.file.pack, s.doc, "", s.disk)
	s.written = s.ed.Version()
	s.ed.SetCursor(cur)
	s.sync(a)
}

func (s *labPage) Update(a *App, msg any) tea.Cmd {
	if s.hear(a, msg) {
		return nil
	}
	switch msg := msg.(type) {
	case Tick:
		if s.ed.Version() != s.written && a.t-s.touched > 1.2 {
			s.save(a)
		} else if s.ed.Version() == s.written && a.top() == Screen(s) {
			s.reload(a)
		}
		return nil
	case edited:
		if msg.key == s.doc {
			s.reload(a)
		}
		return nil
	case Key:
		switch msg.Name {
		case "ctrl+s":
			if s.save(a) {
				a.say("Saved.", art.Happy)
			}
			return nil
		case "f2":
			return a.push(newCards(a, ""))
		case "f3":
			s.save(a)
			return a.push(newReplay(a, s.file.name(), s.pack, s.text(), "Your page", nil))
		case "f5":
			s.onGoal = !s.onGoal
			return nil
		case "ctrl+n":
			s.nextHole()
			s.onGoal = false
			s.sync(a)
			return nil
		case "ctrl+e":
			if !s.save(a) {
				return nil
			}
			cmd := outsideEditor(s.file.path, s.ed.Cursor().Line+1)
			if cmd == nil {
				a.say("No editor found. Set $EDITOR to the one you like.", art.Worried)
				return nil
			}
			cmd.Dir = s.pack.Dir
			return tea.ExecProcess(cmd, func(err error) tea.Msg { return edited{s.doc, err} })
		case "esc":
			if s.onGoal {
				s.onGoal = false
				return nil
			}
			if typed, _ := s.ed.Abbreviation(1); typed == "" {
				return a.pop()
			}
		}
		if s.onGoal {
			s.pane.key(msg.Name, 10)
			return nil
		}
	case Click:
		s.onGoal = msg.ID == "goal"
	case Wheel:
		if msg.ID == "goal" {
			s.pane.top += msg.By
			return nil
		}
	}
	before := s.ed.Version()
	_, cmd := s.edit(a, msg)
	if s.ed.Version() != before {
		s.touched = a.t
	}
	return cmd
}

func (s *labPage) Draw(a *App, c *tui.Canvas) {
	name := s.file.name()
	if s.ed.Version() != s.written {
		name += " •"
	}
	foot := s.symbolHint()
	c.PutRight(1, c.H()-1, foot, tui.FG(a.th.Dim))
	c = c.Sub(0, 0, c.W(), c.H()-1)
	if c.W() >= 104 {
		gw := min(max(c.W()*2/5, 38), 76)
		s.drawEditor(a, c.Sub(0, 0, c.W()-gw, c.H()), name, !s.onGoal)
		s.drawGoal(a, c.Sub(c.W()-gw, 0, gw, c.H()), s.onGoal)
	} else {
		h := c.H() * 2 / 5
		s.drawGoal(a, c.Sub(0, 0, c.W(), h), s.onGoal)
		s.drawEditor(a, c.Sub(0, h, c.W(), c.H()-h), name, !s.onGoal)
	}
}
