package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/editor"
	"leanvoyage/internal/game"
	"leanvoyage/internal/tui"
)

// buttons is a row of choices at the bottom of a popup.
type buttons struct {
	at     int
	labels []string
}

// update handles keys and clicks and returns the choice made, or -1.
func (b *buttons) update(msg any) int {
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "left", "shift+tab":
			b.at = (b.at + len(b.labels) - 1) % len(b.labels)
		case "right", "tab":
			b.at = (b.at + 1) % len(b.labels)
		case "enter":
			return b.at
		}
	case Click:
		if kind, n := tui.ParseID(msg.ID); kind == "button" && n < len(b.labels) && !msg.Drag {
			b.at = n
			return n
		}
	}
	return -1
}

func (b *buttons) draw(a *App, c *tui.Canvas, y int) {
	w := 0
	for _, l := range b.labels {
		w += tui.Width(l) + 6
	}
	x := max((c.W()-w+2)/2, 0)
	for i, l := range b.labels {
		x = a.button(c, x, y, tui.ID("button", i), l, i == b.at) + 2
	}
}

// confirm asks a question.
type confirm struct {
	heading, text, yes, no string
	act, back              func(a *App) tea.Cmd
	buttons
}

func (s *confirm) Name(*App) string { return s.heading }
func (s *confirm) Hints(*App) []Hint {
	return []Hint{{"left", "Choose"}, {"enter", "OK"}, {"esc", s.no}}
}
func (s *confirm) Enter(*App) tea.Cmd { s.labels = []string{s.yes, s.no}; return nil }
func (s *confirm) Size(*App) (int, int) {
	return 60, len(tui.WrapText(s.text, 54)) + 6
}

func (s *confirm) Update(a *App, msg any) tea.Cmd {
	choice := s.update(msg)
	if k, ok := msg.(Key); ok {
		switch k.Name {
		case "esc", "n":
			choice = 1
		case "y":
			choice = 0
		}
	}
	switch choice {
	case 0:
		a.drop()
		return s.act(a)
	case 1:
		a.drop()
		if s.back != nil {
			return s.back(a)
		}
		return a.enter()
	}
	return nil
}

func (s *confirm) Draw(a *App, c *tui.Canvas) {
	box := a.panel(c, s.heading, true)
	for i, l := range tui.WrapText(s.text, box.W()-2) {
		box.Draw(1, 1+i, l, tui.FG(a.th.Text))
	}
	s.draw(a, box, box.H()-1)
}

// story is a short scene: the co-pilot says a few lines, typed out one after
// the other.
type story struct {
	heading string
	lines   []string
	then    func(a *App) tea.Cmd
	at      int
	since   float64
}

// tell shows a scene unless the player has seen it or skips stories, then goes on.
func (a *App) tell(key, heading string, lines []string, then func(a *App) tea.Cmd) tea.Cmd {
	if len(lines) == 0 || a.St.Seen[key] || a.St.Settings.SkipStory {
		if then != nil {
			return then(a)
		}
		return nil
	}
	a.St.Seen[key] = true
	return a.push(&story{heading: heading, lines: lines, then: then, since: a.t})
}

func (a *App) tellOnce(key, heading string, lines []string) tea.Cmd {
	return a.tell(key, heading, lines, nil)
}

func (s *story) Name(*App) string { return s.heading }
func (s *story) Hints(*App) []Hint {
	return []Hint{{"enter", "Go on"}, {"esc", "Skip"}}
}

func (s *story) Size(a *App) (int, int) {
	w := min(84, a.w-4)
	h := 0
	for _, l := range s.lines {
		h += len(tui.WrapText(l, w-art.RobotW-8)) + 1
	}
	return w, max(h+5, art.RobotH+4)
}

// typed is how many letters of the current line are out.
func (s *story) typed(a *App) int {
	if a.St.Settings.ReducedMotion {
		return 1 << 20
	}
	return int((a.t - s.since) * 55)
}

func (s *story) Update(a *App, msg any) tea.Cmd {
	next := false
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "esc":
			s.at = len(s.lines)
			next = true
		case "enter", "right", "down":
			next = true
		}
	case Click:
		next = !msg.Drag
	}
	if !next {
		return nil
	}
	if s.at < len(s.lines) && s.typed(a) < len([]rune(s.lines[s.at])) {
		s.since = -1e6 // show the whole line first
		return nil
	}
	s.at++
	s.since = a.t
	if s.at < len(s.lines) {
		return nil
	}
	a.drop()
	if s.then != nil {
		return s.then(a)
	}
	return a.enter()
}

func (s *story) Draw(a *App, c *tui.Canvas) {
	th := a.th
	box := a.panel(c, s.heading, true)
	box.Mark("story", 0, 0, box.W(), box.H())
	mood := art.Calm
	talking := s.at < len(s.lines) && s.typed(a) < len([]rune(s.lines[s.at]))
	if talking {
		mood = art.Happy
	}
	art.Robot(box.Sub(0, max((box.H()-art.RobotH)/2, 0), art.RobotW, art.RobotH), th, mood, a.scene())
	x, y := art.RobotW+3, 1
	for i := 0; i <= s.at && i < len(s.lines); i++ {
		who, text, ok := strings.Cut(s.lines[i], ": ")
		if !ok {
			who, text = "", s.lines[i]
		}
		style := tui.FG(th.Text)
		if i < s.at {
			style = tui.FG(th.Dim)
		}
		if who == "LOG" {
			style = style.With(tui.Italic)
		}
		if i == s.at {
			if r := []rune(text); s.typed(a) < len(r) {
				text = string(r[:max(s.typed(a), 0)])
				if n := strings.Count(text, "`"); n%2 == 1 {
					text += "`"
				}
			}
		}
		for _, l := range tui.Line(a.inline(text, style)).Wrap(box.W()-x-1, 0) {
			box.PutLine(x, y, l)
			y++
		}
		y++
	}
	at := fmt.Sprintf("%d/%d", min(s.at+1, len(s.lines)), len(s.lines))
	box.PutRight(0, box.H()-1, at+"  ⏎", tui.FG(th.Dim))
}

// hintBox shows the hints taken so far.
type hintBox struct {
	m        *curriculum.Mission
	strength int
	buttons
}

func (s *hintBox) Name(*App) string { return "Hint" }
func (s *hintBox) Hints(*App) []Hint {
	h := []Hint{{"enter", "OK"}, {"esc", "Close"}}
	if s.strength < 2 && s.m.MoreHint != "" {
		h = append(h, Hint{"f1", "Stronger hint"})
	}
	return h
}
func (s *hintBox) Enter(*App) tea.Cmd {
	s.labels = []string{"Back to work"}
	if s.strength < 2 && s.m.MoreHint != "" {
		s.labels = append(s.labels, "Stronger hint")
	}
	return nil
}

func (s *hintBox) lines(a *App, w int) []tui.Line {
	out := a.markdown(s.m.Hint, w)
	if s.strength > 1 && s.m.MoreHint != "" {
		out = append(out, nil, tui.Line{{Text: "Stronger hint", Style: tui.FG(a.th.Goal).With(tui.Bold)}})
		out = append(out, a.markdown(s.m.MoreHint, w)...)
	}
	return out
}
func (s *hintBox) Size(a *App) (int, int) {
	w := min(76, a.w-4)
	return w, len(s.lines(a, w-7)) + 6
}

func (s *hintBox) Update(a *App, msg any) tea.Cmd {
	choice := s.update(msg)
	if k, ok := msg.(Key); ok {
		switch k.Name {
		case "esc":
			choice = 0
		case "f1":
			choice = min(1, len(s.labels)-1)
		}
	}
	switch choice {
	case 0:
		return a.pop()
	case 1:
		s.strength = 2
		a.St.TakeHint(s.m.Key(), 2)
		a.keep()
		s.at = 0
		return s.Enter(a)
	}
	return nil
}

func (s *hintBox) Draw(a *App, c *tui.Canvas) {
	box := a.panel(c, "Hint", true)
	var p pager
	p.draw(a, box.Sub(1, 1, box.W()-2, box.H()-3), s.lines(a, box.W()-4))
	s.draw(a, box, box.H()-1)
}

// solution shows the reference proof.
type solution struct {
	m *curriculum.Mission
	pager
}

func (s *solution) Name(*App) string { return "Solution" }
func (s *solution) Hints(*App) []Hint {
	return []Hint{{"up", "Scroll"}, {"f3", "Replay it step by step"}, {"esc", "Close"}}
}
func (s *solution) text() string { return strings.TrimSpace(curriculum.Split(s.m.Solution).Body) }
func (s *solution) Size(a *App) (int, int) {
	lines := strings.Split(s.text(), "\n")
	return max(widest(lines)+8, 60), len(lines) + 4
}

func (s *solution) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Key:
		switch msg.Name {
		case "esc", "enter", "f4":
			return a.pop()
		case "f3":
			return a.swap(newReplay(a, s.m.Title, s.m.Unit.Course.Pack, s.m.Solution, "The reference proof", nil))
		}
		s.key(msg.Name, 10)
	case Wheel:
		s.top += msg.By
	}
	return nil
}

func (s *solution) Draw(a *App, c *tui.Canvas) {
	title := "Reference proof"
	if s.m.Unofficial {
		title = "Reference proof (ours, not the course's)"
	}
	box := a.panel(c, title, true)
	var lines []tui.Line
	for _, l := range editor.Colored(a.th, s.text()) {
		lines = append(lines, l.Wrap(box.W()-3, 4)...)
	}
	s.pager.draw(a, box.Sub(1, 1, box.W()-1, box.H()-1), lines)
}

// reward celebrates a solved mission.
type reward struct {
	m     *curriculum.Mission
	r     game.Reward
	since float64
	next  *curriculum.Mission
	buttons
}

func newReward(a *App, m *curriculum.Mission, r game.Reward) *reward {
	s := &reward{m: m, r: r, since: a.t, next: a.after(m)}
	s.labels = []string{"Stay here", "Replay the proof", "Map"}
	if s.next != nil {
		s.labels = append([]string{"Next mission"}, s.labels...)
	}
	return s
}

// after is the mission to do once m is done: the next open one on the planet,
// or else what the map suggests.
func (a *App) after(m *curriculum.Mission) *curriculum.Mission {
	open := func(n *curriculum.Mission) bool {
		r := a.St.Missions[n.Key()]
		return r == nil || r.Stars == 0
	}
	for _, n := range m.Unit.Missions[m.Index+1:] {
		if open(n) && !n.Ungraded {
			return n
		}
	}
	for _, n := range m.Unit.Missions[:m.Index] {
		if open(n) && n.Counts() {
			return n
		}
	}
	return a.St.Next(a.Cat)
}

func (s *reward) Name(*App) string { return "Mission complete" }
func (s *reward) Hints(*App) []Hint {
	return []Hint{{"enter", "Go on"}, {"left", "Choose"}, {"esc", "Stay"}}
}

func (s *reward) notes(a *App) []tui.Line {
	th := a.th
	var out []tui.Line
	add := func(mark string, col tui.Color, text string) {
		out = append(out, tui.Line{{Text: mark + " ", Style: tui.FG(col).With(tui.Bold)}, {Text: text, Style: tui.FG(th.Text)}})
	}
	if s.r.LevelAfter > s.r.LevelBefore {
		add("▲", th.Accent, fmt.Sprintf("Level %d. Rank: %s", s.r.LevelAfter, game.Rank(s.r.LevelAfter)))
	}
	for _, x := range s.r.Achievements {
		add("★", th.Star, "Badge: "+x.Name+". "+x.How+".")
	}
	if s.r.UnitDone {
		add("●", th.Good, "Planet "+a.unitStory(s.m.Unit).Planet+" is fully charted.")
	}
	if n := len(s.r.Opened); n == 1 {
		add("✦", th.Accent2, "New planet in range: "+a.unitTitle(s.r.Opened[0]))
	} else if n > 1 {
		add("✦", th.Accent2, fmt.Sprintf("%d new planets in range, starting with %s", n, a.unitTitle(s.r.Opened[0])))
	}
	if s.r.Stars < 3 {
		add("·", th.Dim, "Start over with ctrl+r, without help, to win all three stars.")
	}
	return out
}

func (s *reward) Size(a *App) (int, int) {
	h := 15
	for _, l := range s.notes(a) {
		h += len(l.Wrap(64, 2))
	}
	return 72, h
}

func (s *reward) Update(a *App, msg any) tea.Cmd {
	choice := s.update(msg)
	if k, ok := msg.(Key); ok && k.Name == "esc" {
		choice = -2
	}
	if choice == -1 {
		return nil
	}
	label := "Stay here"
	if choice >= 0 {
		label = s.labels[choice]
	}
	a.drop()
	act := map[string]func(*App) tea.Cmd{
		"Next mission": func(a *App) tea.Cmd { return a.goTo(s.next) },
		"Stay here":    func(a *App) tea.Cmd { return a.enter() },
		"Map":          func(a *App) tea.Cmd { return a.home(newGalaxy(a), newSystem(a, s.m.Unit.Course, s.m)) },
		"Replay the proof": func(a *App) tea.Cmd {
			text, _ := s.m.Read()
			return a.push(newReplay(a, s.m.Title, s.m.Unit.Course.Pack, text, "Your proof", nil))
		},
	}[label]
	u := s.m.Unit
	ending := func(a *App) tea.Cmd {
		if !s.r.CourseDone {
			return act(a)
		}
		return a.tell("end:"+u.Course.ID, a.galaxy(u.Course).Name, a.Lib.Stories[u.Course.ID].Ending, act)
	}
	if s.r.UnitDone {
		return a.tell("clear:"+u.Key(), "Planet "+a.unitStory(u).Planet, a.unitStory(u).Clear, ending)
	}
	return ending(a)
}

func (s *reward) Draw(a *App, c *tui.Canvas) {
	th := a.th
	age := a.t - s.since
	if a.St.Settings.ReducedMotion {
		age = 10
	}
	box := a.panel(c, "Mission complete", true)
	word := "PROVED"
	switch {
	case s.m.Boss:
		word = "BOSS DOWN"
	case s.r.Stars == 3 && s.m.Index%3 == 1:
		word = "FLAWLESS"
	case len(curriculum.Holes(s.m.Template)) == 0 || !strings.Contains(s.m.Template, "theorem"):
		word = "SOLVED"
	}
	if s.m.Boss && box.W() < art.LetterW(word) {
		word = "VICTORY"
	}
	a.banner(box, 1, word, a.scene(), th.Goal, th.Accent2, th.Accent)
	box.PutCenter(6, s.m.Title, tui.FG(th.Bright).With(tui.Bold))
	x := box.W()/2 - 5
	for i := range 3 { // the stars land one after the other
		st, g := tui.FG(th.Faint), "☆"
		if i < s.r.Stars && age > 0.5+0.35*float64(i) {
			g, st = "★", tui.FG(th.Star).With(tui.Bold)
			if age < 0.7+0.35*float64(i) {
				st = tui.FG(th.Bright).With(tui.Bold)
			}
		}
		box.Draw(x+4*i+1, 8, g, st)
	}
	xp := s.r.XP
	if age < 2.2 {
		xp = int(float64(xp) * max(age-1.2, 0))
	}
	text := fmt.Sprintf("+%d XP", xp)
	if s.r.XP == 0 {
		text = "already logged at this rank or better"
	}
	box.PutCenter(9, text, tui.FG(th.Accent))
	y := 11
	for _, n := range s.notes(a) {
		for _, l := range n.Wrap(box.W()-4, 2) {
			box.PutLine(2, y, l)
			y++
		}
	}
	s.draw(a, box, box.H()-1)
	art.Burst(box.Sub(0, 0, box.W(), box.H()-1), th, age, s.m.Index) // last, so that it leaves the words alone
}

// help lists the keys.
type help struct{ pager }

func (s *help) Name(*App) string       { return "Help" }
func (s *help) Hints(*App) []Hint      { return []Hint{{"up", "Scroll"}, {"esc", "Close"}} }
func (s *help) Size(a *App) (int, int) { return 78, a.h - 4 }
func (s *help) Update(a *App, msg any) tea.Cmd {
	switch msg := msg.(type) {
	case Key:
		if !s.key(msg.Name, 10) {
			return a.pop()
		}
	case Wheel:
		s.top += msg.By
	}
	return nil
}

// helpHere is the help without the keys that do nothing in a browser.
func helpHere() string {
	if !inBrowser {
		return helpText
	}
	var kept []string
	for _, line := range strings.Split(helpText, "\n") {
		if !strings.HasPrefix(line, "| `ctrl+e` |") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

const helpText = "" +
	"## Everywhere\n\n" +
	"| Key | What it does |\n|---|---|\n" +
	"| `ctrl+p` | Go to any page, mission, guide or card by typing part of its name |\n" +
	"| arrows or `h j k l` | Move. The mouse works on everything too |\n" +
	"| `enter`, `esc` | Open, go back |\n" +
	"| `ctrl+q` | Quit. Everything is saved |\n\n" +
	"## On a mission\n\n" +
	"| Key | What it does |\n|---|---|\n" +
	"| `ctrl+s` | Check your proof |\n" +
	"| `ctrl+n` or `F8` | Jump to the next `sorry`. Some browsers keep `ctrl+n` for themselves |\n" +
	"| `F1`, `F4` | Hint, solution. They cost stars; starting over wins them back |\n" +
	"| `F2`, `F6`, `F7` | Tactic cards, guide of this planet, its pictures |\n" +
	"| `F3` | Replay your proof line by line |\n" +
	"| `F5` | Move between editor, lesson and goal. The lesson widens while you read it |\n" +
	"| `ctrl+e` | Open the file in `$VISUAL`, `$EDITOR` or nvim |\n" +
	"| `ctrl+l` | Show the whole file, with imports and the lesson |\n" +
	"| `ctrl+r` | Start over |\n\n" +
	"## In the editor\n\n" +
	"| Key | What it does |\n|---|---|\n" +
	"| `\\` and a name | Symbols: `\\to` gives →. Put the cursor on a symbol to see its name |\n" +
	"| `ctrl+z`, `ctrl+y` | Undo, redo |\n" +
	"| `shift` and arrows | Select. `ctrl+c`, `ctrl+x`, `ctrl+v` copy, cut, paste |\n" +
	"| `ctrl+a` | Select everything |\n" +
	"| `ctrl+/` | Comment lines in or out |\n" +
	"| `alt+up`, `alt+down` | Move lines |\n" +
	"| `tab`, `shift+tab` | Indent, unindent |\n\n" +
	"## Stars\n\n" +
	"Three without help, two with a hint, one after the solution. A planet opens when most of the one before it is done. The settings switch the locks off.\n"

func (s *help) Draw(a *App, c *tui.Canvas) {
	box := a.panel(c, "Help", true)
	s.pager.draw(a, box, a.markdown(helpHere()+symbolTable(), box.W()-2))
}

func symbolTable() string {
	var b strings.Builder
	b.WriteString("\n## Common symbols\n\n| Symbol | Type | Symbol | Type |\n|---|---|---|---|\n")
	all := strings.Split("→ ↔ ∧ ∨ ¬ ∀ ∃ ≠ ≤ ≥ ⟨ ⟩ ∈ ⊆ ∩ ∪ ∑ • ‖ ⟪ λ η ε ℝ ℕ ₁ ² · ←", " ")
	for i := 0; i+1 < len(all); i += 2 {
		fmt.Fprintf(&b, "| `%s` | `%s` | `%s` | `%s` |\n", all[i], editor.HowToType(all[i]), all[i+1], editor.HowToType(all[i+1]))
	}
	return b.String()
}
