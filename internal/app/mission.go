package app

import (
	"context"

	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/editor"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

type focus int

const (
	onEditor focus = iota
	onLesson
	onGoal
)

// mission is the page where proofs are written.
type mission struct {
	m *curriculum.Mission
	bench
	source curriculum.Source

	focus  focus
	tab    focus // shown beside the editor in a small window
	lesson pager

	checking bool
	cancel   context.CancelFunc
	verdict  []tui.Line // what the last check said, if it failed
	mood     art.Mood
	quip     string

	disk     string // the file as we last read or wrote it
	written  int    // editor version saved last
	touched  float64
	looked   float64
	holes    int
	health   float64 // of a boss, as drawn; follows the holes slowly
	hits     float64 // when a hole was closed last
	conflict bool
}

type checked struct {
	key, text string
	result    lean.Result
	err       error
}

type edited struct {
	key string
	err error
}

func newMission(a *App, m *curriculum.Mission) *mission {
	text, err := m.Read()
	s := &mission{m: m, tab: onLesson, disk: text}
	s.load(text)
	s.holes = len(curriculum.Holes(s.ed.Text()))
	s.health = float64(s.holes)
	s.nextHole()
	s.quip, s.mood = s.hello(a), art.Calm
	if err != nil {
		s.quip, s.mood = "I could not read your file: "+err.Error(), art.Worried
	}
	return s
}

// load puts a file into the editor. The template's imports and lesson stay
// hidden as long as the file still starts with them.
func (s *mission) load(text string) {
	s.source = curriculum.Split(s.m.Template)
	prefix := s.source.Prefix
	body, ok := strings.CutPrefix(text, prefix)
	if !ok {
		own := curriculum.Split(text)
		prefix, body = own.Prefix, own.Body
	}
	s.bench = newBench(s.m.Unit.Course.Pack, s.m.Key(), prefix, body)
	s.written = s.ed.Version()
}

func (s *mission) Name(*App) string { return s.m.Title }
func (s *mission) Typing() bool     { return s.focus == onEditor }
func (s *mission) Calm() bool       { return true }

func (s *mission) Hints(a *App) []Hint {
	h := []Hint{{"ctrl+s", "Check"}, {"f1", "Hint"}, {"f2", "Cards"}, {"f3", "Replay"}, {"f4", "Solution"}, {"f5", "Switch pane"},
		{"f6", "Guide"}, {"f7", "Picture"}, {"ctrl+n", "Next sorry"}, {"ctrl+e", "Editor"}, {"ctrl+r", "Start over"}, {"esc", "Map"}}
	if len(a.Lib.DiagramsFor(s.m.Unit.Course.ID, s.m.Unit.ID)) == 0 {
		h = append(h[:7], h[8:]...)
	}
	return h
}

func (s *mission) Enter(a *App) tea.Cmd {
	a.St.Last = s.m.Key()
	s.sent = false
	s.sync(a)
	u := s.m.Unit
	return a.tellOnce("arrive:"+u.Key(), "Planet "+a.unitStory(u).Planet, a.unitStory(u).Arrive)
}

func (s *mission) Leave(a *App) {
	if s.cancel != nil {
		s.cancel()
	}
	s.save(a)
	a.keep()
}

// save writes the player's file if it changed.
func (s *mission) save(a *App) bool {
	if s.conflict {
		return false
	}
	text := s.text()
	if text == s.disk {
		s.written = s.ed.Version()
		return true
	}
	if err := s.m.Write(text); err != nil {
		a.say("Could not write your file: "+err.Error(), art.Worried)
		return false
	}
	s.disk, s.written = text, s.ed.Version()
	return true
}

// look notices changes made by another program.
func (s *mission) look(a *App) tea.Cmd {
	s.looked = a.t
	raw, err := os.ReadFile(s.m.Path())
	if err != nil || string(raw) == s.disk || s.conflict {
		return nil
	}
	theirs := string(raw)
	if s.text() == s.disk || s.text() == theirs {
		s.take(a, theirs)
		a.say("Loaded the changes made outside the game.", art.Calm)
		return nil
	}
	s.conflict = true
	return a.push(&confirm{
		heading: "Two versions", text: "This file was changed by another program while you were editing it here. Which one do you want to keep?",
		yes: "Mine", no: "The other one",
		act:  func(a *App) tea.Cmd { s.conflict, s.disk = false, theirs; s.save(a); return nil },
		back: func(a *App) tea.Cmd { s.conflict = false; s.take(a, theirs); return nil },
	})
}

func (s *mission) take(a *App, text string) {
	cur := s.ed.Cursor()
	s.load(text)
	s.ed.SetCursor(cur)
	s.disk = text
	s.sync(a)
}

func (s *mission) Update(a *App, msg any) tea.Cmd {
	if s.hear(a, msg) {
		return nil
	}
	switch msg := msg.(type) {
	case Tick:
		s.health += (float64(s.holes) - s.health) * 0.18
		if a.top() != Screen(s) {
			return nil
		}
		if s.ed.Version() != s.written && a.t-s.touched > 1.2 {
			s.save(a)
		}
		if a.t-s.looked > 1 {
			return s.look(a)
		}
	case checked:
		if msg.key == s.m.Key() {
			return s.judge(a, msg)
		}
	case edited:
		if msg.key == s.m.Key() {
			if msg.err != nil {
				a.say("The editor did not run: "+msg.err.Error(), art.Worried)
			}
			return s.look(a)
		}
	case Key:
		return s.key(a, msg)
	case Paste:
		if s.focus == onEditor {
			s.edit(a, msg)
			s.touch(a)
		}
	case Click:
		switch msg.ID {
		case "editor":
			s.focus = onEditor
			_, cmd := s.edit(a, msg)
			return cmd
		case "lesson":
			s.focus = onLesson
		case "goal":
			s.focus = onGoal
		case "tab:lesson":
			s.tab = onLesson
		case "tab:goal":
			s.tab = onGoal
		}
	case Wheel:
		switch msg.ID {
		case "lesson":
			s.lesson.top += msg.By
		case "goal":
			s.pane.top += msg.By
		default:
			s.edit(a, msg)
		}
	}
	return nil
}

// touch reacts to an edit: it counts the holes left.
func (s *mission) touch(a *App) {
	s.touched = a.t
	n := len(curriculum.Holes(s.ed.Text()))
	if n < s.holes {
		s.hits = a.t
	}
	s.holes = n
}

func (s *mission) key(a *App, k Key) tea.Cmd {
	switch k.Name {
	case "ctrl+s":
		return s.check(a)
	case "f1":
		return s.hint(a)
	case "f2":
		return a.push(newCards(a, s.tacticHere()))
	case "f3":
		s.save(a)
		return a.push(newReplay(a, s.m.Title, s.pack, s.text(), "Your proof", nil))
	case "f4":
		return s.solution(a)
	case "f5":
		s.focus = (s.focus + 1) % 3
		if s.focus != onEditor {
			s.tab = s.focus
		}
		return nil
	case "f6":
		return a.push(newCodex(a, s.m.Unit))
	case "f7":
		return a.push(newPictures(a, s.m.Unit))
	case "ctrl+n":
		if !s.nextHole() {
			a.say("No sorry left. Press ctrl+s to check.", art.Happy)
		}
		s.focus = onEditor
		s.sync(a)
		return nil
	case "ctrl+e":
		return s.outside(a)
	case "ctrl+r":
		return a.push(&confirm{
			heading: "Start over?", text: "The template comes back and this attempt can earn three stars again. Your current text is kept beside the file.",
			yes: "Start over", no: "Keep working",
			act: func(a *App) tea.Cmd { return s.restart(a) },
		})
	case "ctrl+l":
		s.toggleWhole()
		s.sync(a)
		return nil
	case "esc":
		if s.focus != onEditor {
			s.focus = onEditor
			return nil
		}
		if typed, _ := s.ed.Abbreviation(1); typed != "" {
			break // it only closes the symbol list
		}
		if _, _, marked := s.ed.Selection(); marked {
			s.ed.SetCursor(s.ed.Cursor())
			s.sync(a)
			return nil
		}
		return a.back(newSystem(a, s.m.Unit.Course, s.m))
	case "ctrl+c":
		if _, _, marked := s.ed.Selection(); !marked {
			a.say("Nothing is selected. ctrl+q quits the game.", art.Calm)
			return nil
		}
	}
	switch s.focus {
	case onLesson:
		s.lesson.key(k.Name, 10)
		return nil
	case onGoal:
		s.pane.key(k.Name, 10)
		return nil
	}
	before := s.ed.Version()
	_, cmd := s.edit(a, k)
	if s.ed.Version() != before {
		s.touch(a)
		if s.tab == onLesson && k.Text != "" {
			s.tab = onGoal // typing means the lesson has been read
		}
	}
	return cmd
}

// tacticHere is the word at the cursor, to open the right card.
func (s *mission) tacticHere() string {
	p := s.ed.Cursor()
	word := ""
	for _, w := range strings.FieldsFunc(s.ed.Line(p.Line), func(r rune) bool { return strings.ContainsRune(" ;<>()[]·,", r) }) {
		word = w
		if strings.Index(s.ed.Line(p.Line), w)+len(w) >= p.Col {
			break
		}
	}
	return word
}

// outside opens the file in the player's own editor.
func (s *mission) outside(a *App) tea.Cmd {
	if !s.save(a) {
		return nil
	}
	if _, err := os.Stat(s.m.Path()); err != nil { // nothing was edited yet
		if err := s.m.Write(s.text()); err != nil {
			a.say("Could not write your file: "+err.Error(), art.Worried)
			return nil
		}
	}
	cmd := outsideEditor(s.m.Path(), s.ed.Cursor().Line+s.offset()+1)
	if cmd == nil {
		a.say("No editor found. Set $EDITOR to the one you like.", art.Worried)
		return nil
	}
	cmd.Dir = s.pack.Dir
	key := s.m.Key()
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return edited{key, err} })
}

// outsideEditor builds the command for $VISUAL, $EDITOR or a common editor.
func outsideEditor(path string, line int) *exec.Cmd {
	for _, name := range []string{os.Getenv("VISUAL"), os.Getenv("EDITOR"), "nvim", "vim", "vi"} {
		words := strings.Fields(name)
		if len(words) == 0 {
			continue
		}
		bin, err := exec.LookPath(words[0])
		if err != nil {
			continue
		}
		args := words[1:]
		switch base := words[0][strings.LastIndexByte(words[0], '/')+1:]; base {
		case "code", "cursor", "codium":
			args = append(args, "--goto", fmt.Sprintf("%s:%d", path, line))
		case "vi", "vim", "nvim", "emacs", "nano", "kak", "micro":
			args = append(args, fmt.Sprintf("+%d", line), path)
		case "hx", "zed", "subl":
			args = append(args, fmt.Sprintf("%s:%d", path, line))
		default:
			args = append(args, path)
		}
		return exec.Command(bin, args...)
	}
	return nil
}

func (s *mission) restart(a *App) tea.Cmd {
	if err := s.m.Reset(a.Now()); err != nil {
		a.say("Could not reset: "+err.Error(), art.Worried)
		return nil
	}
	a.St.Restart(s.m.Key())
	a.keep()
	s.disk = s.m.Template
	s.load(s.m.Template)
	s.verdict = nil
	s.holes = len(curriculum.Holes(s.ed.Text()))
	s.nextHole()
	s.sync(a)
	s.quip, s.mood = "Clean slate. Three stars are on the table again.", art.Calm
	return nil
}

// check runs Lean on the mission.
func (s *mission) check(a *App) tea.Cmd {
	if s.checking {
		return nil
	}
	s.ed.SetCursor(s.ed.Cursor()) // finishes a half-typed symbol
	s.sync(a)
	if !s.save(a) {
		return nil
	}
	a.St.Last = s.m.Key()
	a.St.Record(s.m.Key()).Checks++
	s.checking, s.verdict = true, nil
	s.quip, s.mood = "Checking.", art.Thinking
	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	m, text := s.m, s.text()
	return func() tea.Msg {
		r, err := a.Lean.Check(ctx, m, text)
		if ctx.Err() != nil {
			return nil
		}
		return checked{m.Key(), text, r, err}
	}
}

// judge reacts to the verdict.
func (s *mission) judge(a *App, c checked) tea.Cmd {
	s.checking = false
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	th := a.th
	if c.err != nil {
		s.mood, s.quip = art.Worried, "I cannot check yet: "+c.err.Error()
		return nil
	}
	r := c.result
	head := func(text string) { s.verdict = []tui.Line{{{Text: text, Style: tui.FG(th.Bad).With(tui.Bold)}}, nil} }
	quote := func(text string) {
		for _, l := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
			s.verdict = append(s.verdict, tui.Line{{Text: l, Style: tui.FG(th.Dim)}})
		}
	}
	s.mood = art.Worried
	switch r.Outcome {
	case lean.Passed:
		s.mood = art.Happy
		s.quip = "Lean accepts it. So do I."
		reward := a.St.Solve(a.Cat, s.m, a.Now())
		a.keep()
		return a.push(newReward(a, s.m, reward))
	case lean.Unfinished:
		n := len(curriculum.Holes(s.text()))
		s.mood = art.Calm
		switch {
		case n == 0:
			s.quip = "It compiles, but it still leans on a sorry somewhere."
		case n == 1:
			s.quip = "Everything so far compiles. One sorry left."
		default:
			s.quip = fmt.Sprintf("Everything so far compiles. %d sorries left.", n)
		}
		s.nextHole()
		s.sync(a)
	case lean.Broken:
		s.quip = "Lean stops at the marked line. The goal panel explains why."
		s.items = nil
		for _, d := range r.Diagnostics {
			if !strings.HasPrefix(d.Message, "declaration uses") {
				s.items = append(s.items, d)
			}
		}
		if c.text == s.text() {
			s.mark()
			for _, m := range s.ed.Marks {
				if m.Severity == editor.Bad {
					s.ed.SetCursor(m.Start)
					break
				}
			}
			s.tab = onGoal
			s.sync(a)
		}
	case lean.OffTask:
		s.quip = "Your file compiles, but it does not do what the mission asks."
		head("The mission's own checks failed")
		changed := false
		for _, d := range r.CheckDiagnostics {
			if d.Severity != lean.Error {
				continue
			}
			if !strings.Contains(d.Message, "did not evaluate to") {
				changed = true
			}
			quote(d.Message)
			s.verdict = append(s.verdict, nil)
		}
		if changed {
			s.quip = "It compiles, but a statement or a type is no longer what the mission asks. ctrl+z takes edits back."
		}
	case lean.WrongOutput:
		s.quip = "It runs, but prints something else."
		head("Expected output")
		quote(r.Expected)
		s.verdict = append(s.verdict, nil, tui.Line{{Text: "Your output", Style: tui.FG(th.Bad).With(tui.Bold)}}, nil)
		quote(r.Actual)
		if r.Detail != "" {
			quote(r.Detail)
		}
	case lean.Smuggled:
		s.quip = "Nice try, Captain. The proof assumes something it should prove."
		head("This proof rests on an extra assumption")
		quote(strings.Join(r.Axioms, "\n"))
	case lean.Stopped:
		s.quip = "I pulled the plug. " + r.Detail
	}
	return nil
}

func (s *mission) hello(a *App) string {
	r := a.St.Missions[s.m.Key()]
	switch {
	case r != nil && r.Stars == 3:
		return "Three stars here already. Changes are free."
	case r != nil && r.Stars > 0:
		return "Solved before, with help. `ctrl+r` starts a clean attempt for three stars."
	case s.m.Ungraded:
		return "Nobody has proved this one yet. Look around, then fly on. If it ever passes, call a journal."
	case s.m.Boss:
		return "This one ties the whole planet together. Each `sorry` you close takes a piece off it."
	case s.holes == 0:
		return "Nothing is missing here, but something is wrong. Find the red mark and fix it."
	case s.holes == 1:
		return "One `sorry` to replace. The goal panel shows what it has to be."
	}
	return fmt.Sprintf("%d sorries to replace. `ctrl+n` jumps from one to the next.", s.holes)
}

func (s *mission) hint(a *App) tea.Cmd {
	m := s.m
	r := a.St.Record(m.Key())
	if m.Hint == "" {
		a.say("No hint for this one. The lesson says it all.", art.Calm)
		return nil
	}
	show := func(a *App) tea.Cmd {
		a.St.TakeHint(m.Key(), 1)
		a.keep()
		return a.push(&hintBox{m: m, strength: max(a.St.Record(m.Key()).Hints, 1)})
	}
	if r.Hints > 0 || r.Solved || r.SawSolution {
		return show(a)
	}
	return a.push(&confirm{
		heading: "Take a hint?", text: "With a hint this attempt earns two stars at most. You can start over later and win back the third.",
		yes: "Show the hint", no: "Not yet", act: show,
	})
}

func (s *mission) solution(a *App) tea.Cmd {
	m := s.m
	if m.Solution == "" {
		a.say("There is no known solution. That is the point.", art.Calm)
		return nil
	}
	r := a.St.Record(m.Key())
	show := func(a *App) tea.Cmd {
		a.St.SeeSolution(m.Key())
		a.keep()
		return a.push(&solution{m: m})
	}
	if r.SawSolution || r.Solved {
		return show(a)
	}
	return a.push(&confirm{
		heading: "Open the solution?", text: "This attempt then earns one star. Reading a proof and rebuilding it from memory is a fair way to learn: start over afterwards for all three.",
		yes: "Open it", no: "Not yet", act: show,
	})
}

func (s *mission) Draw(a *App, c *tui.Canvas) {
	th := a.th
	y := 0
	if s.m.Boss && len(curriculum.Holes(s.m.Template)) > 0 {
		s.drawBoss(a, c.Sub(0, 0, c.W(), 1))
		y = 1
	}
	foot := 3
	if c.H() < 26 {
		foot = 1
	}
	area := c.Sub(0, y, c.W(), c.H()-y-foot)
	name := "Editor"
	if s.whole {
		name = "Editor: whole file"
	}
	if s.ed.Version() != s.written {
		name += " •"
	}
	if area.W() >= 116 {
		lw := min(max(area.W()*31/100, 38), 72)
		gw := min(max(area.W()*29/100, 34), 64)
		s.drawLesson(a, area.Sub(0, 0, lw, area.H()))
		s.drawEditor(a, area.Sub(lw, 0, area.W()-lw-gw, area.H()), name, s.focus == onEditor)
		s.drawRight(a, area.Sub(area.W()-gw, 0, gw, area.H()))
	} else {
		ph := area.H() * 46 / 100
		pane := area.Sub(0, 0, area.W(), ph)
		if s.tab == onLesson {
			s.drawLesson(a, pane)
		} else {
			s.drawRight(a, pane)
		}
		x := area.W() - 19
		for _, t := range []struct {
			label, id string
			on        bool
		}{{" Lesson ", "tab:lesson", s.tab == onLesson}, {" Goal ", "tab:goal", s.tab == onGoal}} {
			st := tui.Style{FG: th.Dim, BG: th.Raised}
			if t.on {
				st = tui.Style{FG: th.BG, BG: th.Accent, Attr: tui.Bold}
			}
			pane.Mark(t.id, x, 0, len(t.label), 1)
			x = pane.Draw(x, 0, t.label, st) + 1
		}
		s.drawEditor(a, area.Sub(0, ph, area.W(), area.H()-ph), name, s.focus == onEditor)
	}
	s.drawFoot(a, c.Sub(0, c.H()-foot, c.W(), foot))
}

func (s *mission) drawRight(a *App, c *tui.Canvas) {
	if s.verdict == nil {
		s.drawGoal(a, c, s.focus == onGoal)
		return
	}
	h := min(max(c.H()/2, 8), len(s.verdict)*2+3)
	if c.H() < 18 {
		h = c.H()
	}
	if h < c.H() {
		s.drawGoal(a, c.Sub(0, 0, c.W(), c.H()-h), s.focus == onGoal)
	}
	box := a.panel(c.Sub(0, c.H()-h, c.W(), h), "Check", false)
	var lines []tui.Line
	for _, l := range s.verdict {
		lines = append(lines, l.Wrap(box.W()-2, 2)...)
	}
	var p pager
	p.draw(a, box, lines)
}

func (s *mission) drawLesson(a *App, c *tui.Canvas) {
	box := a.panel(c, "Lesson", s.focus == onLesson)
	box.Mark("lesson", 0, 0, box.W(), box.H())
	lines := a.markdown(curriculum.InGame(s.m.Lesson()), box.W()-2)
	if s.m.Credit != "" {
		lines = append(lines, nil)
		lines = append(lines, tui.Line{{Text: s.m.Credit, Style: tui.FG(a.th.Dim).With(tui.Italic)}}.Wrap(box.W()-2, 0)...)
	}
	if s.m.Unofficial {
		lines = append(lines, nil)
		lines = append(lines, tui.Line{{Text: "The course leaves this proof open. The reference proof here is ours, not an official one.", Style: tui.FG(a.th.Dim).With(tui.Italic)}}.Wrap(box.W()-2, 0)...)
	}
	s.lesson.draw(a, box, lines)
}

func (s *mission) drawBoss(a *App, c *tui.Canvas) {
	th := a.th
	c.Fill(tui.Mix(th.BG, th.Bad, 0.16))
	total := len(curriculum.Holes(s.m.Template))
	x := c.Draw(1, 0, "◆ BOSS ", tui.FG(th.Bad).With(tui.Bold))
	w := min(max(c.W()/3, 16), 40)
	hot := th.Bad
	if d := a.t - s.hits; s.hits > 0 && d < 0.6 {
		hot = tui.Mix(th.Bright, th.Bad, d/0.6)
	}
	c.Bar(x+1, 0, w, s.health/float64(total), tui.Mix(th.BG, th.Bad, 0.3), hot, tui.Mix(hot, th.Goal, 0.6))
	left := "one sorry left"
	if s.holes == 0 {
		left = "wide open: ctrl+s to finish it"
	} else if s.holes > 1 {
		left = fmt.Sprintf("%d sorries left", s.holes)
	}
	c.PutFit(x+w+3, 0, c.W()-x-w-4, left, tui.FG(th.Text))
}

func (s *mission) drawFoot(a *App, c *tui.Canvas) {
	th := a.th
	c.Fill(th.BG)
	quip, mood := s.quip, s.mood
	if s.checking {
		quip = "Checking" + strings.Repeat(".", int(a.t*3)%4)
	}
	status := s.symbolHint()
	if s.focus != onEditor {
		status = "arrows scroll, esc returns to the editor"
	}
	room := c.W() - tui.Width(status) - 3
	if c.H() == 1 {
		x := c.Draw(1, 0, map[art.Mood]string{art.Calm: "◉ ◉", art.Happy: "^ ^", art.Worried: "◉_◉", art.Thinking: "● ○"}[mood]+"  ", tui.FG(th.Accent).With(tui.Bold))
		rows := (tui.Line(a.inline(quip, tui.FG(th.Text)))).Wrap(room-x, 0)
		if len(rows) > 1 { // one row for everything: show the first sentence
			short, _, _ := strings.Cut(quip, ". ")
			rows = tui.Line(a.inline(strings.TrimSuffix(short, ".")+".", tui.FG(th.Text))).Wrap(room-x, 0)
		}
		c.PutLine(x, 0, rows[0])
	} else {
		a.speech(c.Sub(1, 0, room, 3), mood, quip)
	}
	if status != "" {
		c.PutRight(1, c.H()-1, status, tui.FG(th.Dim))
	}
}
