// Package app is the game as the player sees it: screens, popups, keys and
// mouse. The rules live in game, the drawing tools in tui and art.
package app

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/game"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

// Lean is what the screens need from the engine. Tests put a script in its
// place.
type Lean interface {
	Show(p *curriculum.Pack, id, text string)
	Ask(id string, p lean.Pos)
	Trace(p *curriculum.Pack, id, text string)
	Rest()
	Check(ctx context.Context, m *curriculum.Mission, source string) (lean.Result, error)
	Out() <-chan any
	Close()
}

// Screen is one page or popup.
type Screen interface {
	// Update handles a Key, Click, Wheel, Paste, Tick or engine message.
	Update(a *App, msg any) tea.Cmd
	Draw(a *App, c *tui.Canvas)
	// Name is the page's place in the breadcrumb.
	Name(a *App) string
	Hints(a *App) []Hint
}

// Optional abilities of a screen.
type (
	enterer interface{ Enter(a *App) tea.Cmd } // called when it comes to the top
	leaver  interface{ Leave(a *App) }         // called when it is closed
	popup   interface{ Size(a *App) (w, h int) }
	bare    interface{ Bare() bool }   // draws the whole window, without bars
	typing  interface{ Typing() bool } // letters are text, not commands
	calm    interface{ Calm() bool }   // little moves, so fewer frames are enough
)

// Input as the screens see it.
type (
	Key   struct{ Name, Text string }
	Click struct {
		ID           string
		X, Y         int // inside the area
		Double, Drag bool
	}
	Wheel struct {
		ID string
		By int
	}
	Paste struct{ Text string }
	Tick  struct{}
)

// Hint is a key shown at the bottom. Clicking it presses the key.
type Hint struct{ Key, Label string }

type toast struct {
	text  string
	style art.Mood
	until float64
}

// App is the whole program.
type App struct {
	Cat  *curriculum.Catalog
	Lib  *content.Library
	St   *game.State
	Lean Lean
	Save string // path of the save file
	Now  func() time.Time

	w, h     int
	begin    time.Time
	t        float64 // seconds since the start
	th       *art.Theme
	stack    []Screen
	zones    []tui.Zone
	hover    string
	held     string // area where the mouse button went down
	last     Click
	lastAt   float64
	cursor   *[2]int
	toasts   []toast
	quitting bool
	manual   bool // tests move the clock and deliver messages themselves
}

// New puts the game together. note is shown once, for example when a damaged
// save was repaired.
func New(cat *curriculum.Catalog, lib *content.Library, st *game.State, savePath, note string, eng Lean) *App {
	a := &App{Cat: cat, Lib: lib, St: st, Lean: eng, Save: savePath, Now: time.Now, w: 100, h: 30}
	a.begin = a.Now()
	a.th = art.ThemeByID(st.Settings.Theme)
	a.stack = []Screen{&title{}}
	if note != "" {
		a.say(note, art.Worried)
	}
	return a
}

type tickMsg struct{}
type engineMsg struct{ msg any }

func (a *App) tick() tea.Cmd {
	if a.manual {
		return nil
	}
	every := 80 * time.Millisecond
	if s, ok := a.top().(calm); ok && s.Calm() || a.St.Settings.ReducedMotion {
		every = 200 * time.Millisecond
	}
	return tea.Tick(every, func(time.Time) tea.Msg { return tickMsg{} })
}

func (a *App) listen() tea.Cmd {
	if a.manual {
		return nil
	}
	return func() tea.Msg {
		if m, ok := <-a.Lean.Out(); ok {
			return engineMsg{m}
		}
		return nil
	}
}

func (a *App) Init() tea.Cmd { return tea.Batch(a.tick(), a.listen(), a.enter()) }

func (a *App) top() Screen { return a.stack[len(a.stack)-1] }

func (a *App) enter() tea.Cmd {
	if s, ok := a.top().(enterer); ok {
		return s.Enter(a)
	}
	return nil
}

// push opens a page or popup.
func (a *App) push(s Screen) tea.Cmd {
	a.stack = append(a.stack, s)
	a.zones = nil // the old areas are gone until the next frame
	return a.enter()
}

// pop closes the top page.
func (a *App) pop() tea.Cmd {
	if len(a.stack) == 1 {
		return nil
	}
	a.drop()
	return a.enter()
}

func (a *App) drop() {
	if s, ok := a.top().(leaver); ok {
		s.Leave(a)
	}
	a.stack = a.stack[:len(a.stack)-1]
	a.zones = nil
}

// swap replaces the top page.
func (a *App) swap(s Screen) tea.Cmd {
	a.drop()
	return a.push(s)
}

// home closes everything above the title page and opens a page there.
func (a *App) home(pages ...Screen) tea.Cmd {
	for len(a.stack) > 1 {
		a.drop()
	}
	for _, p := range pages {
		a.stack = append(a.stack, p)
	}
	a.zones = nil
	return a.enter()
}

// say shows a short message in the corner.
func (a *App) say(text string, mood art.Mood) {
	// A new warning replaces the last one, so they do not pile up.
	a.toasts = slices.DeleteFunc(a.toasts, func(t toast) bool { return t.text == text || t.style == art.Worried && mood == art.Worried })
	a.toasts = append(a.toasts, toast{text, mood, a.t + 3.5 + float64(len(text))/30})
	if len(a.toasts) > 3 {
		a.toasts = a.toasts[1:]
	}
}

// keep writes the save file.
func (a *App) keep() {
	if a.Save == "" {
		return
	}
	if err := a.St.Save(a.Save); err != nil {
		a.say("Could not save your progress: "+err.Error(), art.Worried)
	}
}

// scene is the time for scenery: it stands still with reduced motion.
func (a *App) scene() float64 {
	if a.St.Settings.ReducedMotion {
		return 1.5
	}
	return a.t
}

// keyOf turns a key press into our own form.
func keyOf(m tea.KeyPressMsg) Key {
	k := Key{Name: m.String()}
	if m.Mod&^(tea.ModShift|tea.ModCapsLock|tea.ModNumLock) == 0 {
		k.Text = m.Text
	}
	if k.Text == " " {
		k.Name = "space"
	}
	return k
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.w, a.h = msg.Width, msg.Height
	case tickMsg:
		a.t = a.Now().Sub(a.begin).Seconds()
		for len(a.toasts) > 0 && a.toasts[0].until < a.t {
			a.toasts = a.toasts[1:]
		}
		return a, tea.Batch(a.tick(), a.all(Tick{}))
	case engineMsg:
		return a, tea.Batch(a.listen(), a.all(msg.msg))
	case tea.KeyPressMsg:
		return a, a.key(keyOf(msg))
	case Key:
		return a, a.key(msg)
	case tea.PasteMsg:
		return a, a.top().Update(a, Paste{strings.ReplaceAll(msg.Content, "\r", "\n")})
	case tea.InterruptMsg:
		return a, a.quit()
	case tea.MouseClickMsg:
		if msg.Button != tea.MouseLeft {
			return a, nil
		}
		return a, a.press(msg.X, msg.Y)
	case tea.MouseReleaseMsg:
		a.held = ""
	case tea.MouseMotionMsg:
		id, _, _ := tui.Hit(a.zones, msg.X, msg.Y)
		a.hover = id
		if a.held != "" && msg.Button == tea.MouseLeft {
			for i := len(a.zones) - 1; i >= 0; i-- {
				if z := a.zones[i]; z.ID == a.held { // keep dragging outside the area
					return a, a.top().Update(a, Click{ID: a.held, X: msg.X - z.X, Y: msg.Y - z.Y, Drag: true})
				}
			}
		}
	case tea.MouseWheelMsg:
		by := 3
		if msg.Button == tea.MouseWheelUp {
			by = -3
		} else if msg.Button != tea.MouseWheelDown {
			return a, nil
		}
		id, _, _ := tui.Hit(a.zones, msg.X, msg.Y)
		return a, a.top().Update(a, Wheel{id, by})
	default:
		return a, a.all(msg)
	}
	return a, nil
}

// all passes a message to every open page, not only the top one.
func (a *App) all(msg any) tea.Cmd {
	var cmds []tea.Cmd
	for _, s := range append([]Screen(nil), a.stack...) {
		cmds = append(cmds, s.Update(a, msg))
	}
	return tea.Batch(cmds...)
}

func (a *App) press(x, y int) tea.Cmd {
	id, dx, dy := tui.Hit(a.zones, x, y)
	a.held = id
	if id == "" {
		return nil
	}
	if key, ok := strings.CutPrefix(id, "key:"); ok {
		return a.key(Key{Name: key})
	}
	c := Click{ID: id, X: dx, Y: dy}
	c.Double = a.last.ID == id && a.last.X == dx && a.last.Y == dy && a.t-a.lastAt < 0.45 && a.lastAt > 0
	a.last, a.lastAt = c, a.t
	if c.Double {
		a.lastAt = 0
	}
	return a.top().Update(a, c)
}

func (a *App) key(k Key) tea.Cmd {
	switch k.Name {
	case "ctrl+q":
		return a.quit()
	case "ctrl+p":
		if _, open := a.top().(*palette); !open {
			return a.push(newPalette(a))
		}
	case "ctrl+z":
		if s, ok := a.top().(typing); !ok || !s.Typing() {
			return tea.Suspend
		}
	case "ctrl+c":
		if s, ok := a.top().(typing); !ok || !s.Typing() {
			return a.push(&confirm{
				heading: "Leave the ship?", text: "Your progress is saved.", yes: "Quit", no: "Stay",
				act: func(a *App) tea.Cmd { return a.quit() },
			})
		}
	}
	if s, ok := a.top().(typing); !ok || !s.Typing() { // vim keys on the maps
		if n, ok := map[string]string{"h": "left", "j": "down", "k": "up", "l": "right", "g": "home", "G": "end", "space": "enter"}[k.Name]; ok {
			k = Key{Name: n}
		}
		if k.Name == "?" {
			if _, open := a.top().(*help); !open {
				return a.push(&help{})
			}
		}
	}
	return a.top().Update(a, k)
}

func (a *App) quit() tea.Cmd {
	for len(a.stack) > 1 {
		a.drop() // screens write their files when they close
	}
	a.keep()
	a.quitting = true
	return tea.Quit
}

// MinW and MinH are the smallest usable window.
const MinW, MinH = 76, 22

// Frame draws the current state.
func (a *App) Frame() *tui.Canvas {
	c := tui.New(a.w, a.h)
	a.cursor = nil
	if a.w < MinW || a.h < MinH {
		c.Fill(a.th.BG)
		c.PutCenter(a.h/2, tui.Fit(fmt.Sprintf("Please enlarge the window to %d x %d", MinW, MinH), a.w), tui.FG(a.th.Warn))
		if os.Getenv("TERM_PROGRAM") == "vscode" { // also VS Code in the browser
			for i, line := range []string{"Click Maximize Panel, left of the ×", "at the top right of this terminal,", "and close the Chat and Explorer bars."} {
				c.PutCenter(a.h/2+2+i, tui.Fit(line, a.w), tui.FG(a.th.Dim))
			}
		}
		a.zones = nil
		return c
	}
	base := len(a.stack) - 1
	for base > 0 {
		if _, over := a.stack[base].(popup); !over {
			break
		}
		base--
	}
	for i := base; i < len(a.stack); i++ {
		s := a.stack[i]
		a.cursor = nil
		if p, over := s.(popup); over {
			c.Fade(a.th.BG, 0.62)
			c.Block()
			w, h := p.Size(a)
			box := c.Center(min(w, a.w-2), min(h, a.h-2))
			box.Fill(a.th.Panel)
			s.Draw(a, box)
			continue
		}
		c.Fill(a.th.BG)
		if b, ok := s.(bare); ok && b.Bare() {
			s.Draw(a, c)
		} else {
			a.topBar(c.Sub(0, 0, a.w, 1))
			s.Draw(a, c.Sub(0, 1, a.w, a.h-2))
		}
	}
	a.hintBar(c.Sub(0, a.h-1, a.w, 1))
	a.drawToasts(c)
	a.zones = c.Zones()
	return c
}

func rgb(c tui.Color) color.Color {
	return color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 255}
}

func (a *App) View() tea.View {
	c := a.Frame()
	v := tea.NewView(c.Render(a.St.Settings.PlainASCII))
	v.AltScreen = true
	v.MouseMode = tea.MouseModeAllMotion
	v.BackgroundColor = rgb(a.th.BG)
	v.WindowTitle = "Lean Voyage"
	if a.quitting {
		v.BackgroundColor = nil
	}
	if a.cursor != nil {
		v.Cursor = tea.NewCursor(a.cursor[0], a.cursor[1])
		v.Cursor.Shape = tea.CursorBar
		v.Cursor.Color = rgb(a.th.Accent)
	}
	return v
}

// showCursor places the text cursor at a point of a window.
func (a *App) showCursor(c *tui.Canvas, x, y int) {
	ox, oy := c.Origin()
	a.cursor = &[2]int{ox + x, oy + y}
}

func (a *App) topBar(c *tui.Canvas) {
	th := a.th
	c.Fill(th.Panel)
	level, into, need := game.Level(a.St.XP())
	stars := 0
	for _, r := range a.St.Missions {
		stars += r.Stars
	}
	right := tui.Line{
		{Text: fmt.Sprintf("Lv %d ", level), Style: tui.FG(th.Accent).With(tui.Bold)},
		{Text: "            ", Style: tui.FG(th.Dim)}, // the bar goes here
		{Text: fmt.Sprintf("  ★ %d", stars), Style: tui.FG(th.Star)},
	}
	if n := a.St.Streak(a.Now()); n > 0 {
		right = append(right, tui.Span{Text: fmt.Sprintf("  ▲ %d day%s", n, plural(n)), Style: tui.FG(th.Goal)})
	}
	x := c.W() - right.Width() - 1
	c.PutLine(x, 0, right)
	c.Bar(x+tui.Width(right[0].Text), 0, 12, float64(into)/float64(need), th.Raised, th.Accent3, th.Accent)

	at := 1
	at = c.Draw(at, 0, "✦ ", tui.FG(th.Star))
	var names []string
	for _, s := range a.stack {
		if _, over := s.(popup); !over {
			names = append(names, s.Name(a))
		}
	}
	long := func(names []string) (w int) {
		for _, n := range names {
			w += tui.Width(n) + 3
		}
		return w
	}
	cut := false
	for len(names) > 1 && long(names)+at > x { // the page itself matters most
		names, cut = names[1:], true
	}
	if cut {
		at = c.Draw(at, 0, "… › ", tui.FG(th.Faint))
	}
	for i, n := range names {
		style := tui.FG(th.Dim)
		if i == len(names)-1 {
			style = tui.FG(th.Bright).With(tui.Bold)
		}
		if i > 0 {
			at = c.Draw(at, 0, " › ", tui.FG(th.Faint))
		}
		at = c.PutFit(at, 0, x-at-2, n, style)
		if at >= x-3 {
			break
		}
	}
}

// hintBar lists the keys of the top page. Keys that do not fit are left out, so
// the important ones come first.
func (a *App) hintBar(c *tui.Canvas) {
	th := a.th
	c.Fill(th.Panel)
	x := 1
	hints := a.top().Hints(a)
	width := func(h Hint) int { return tui.Width(a.keyLabel(h.Key)) + tui.Width(h.Label) + 3 }
	if _, over := a.top().(popup); !over {
		always := []Hint{{"ctrl+p", "Go to"}}
		if s, ok := a.top().(typing); ok && s.Typing() {
			always[0].Label = "All commands"
		} else {
			always = append(always, Hint{"?", "Help"})
		}
		room := c.W() - x
		for _, h := range always {
			room -= width(h) + 1
		}
		for i, h := range hints {
			if room -= width(h) + 1; room < 0 {
				hints = hints[:i]
				break
			}
		}
		hints = append(slices.Clip(hints), always...)
	}
	for _, h := range hints {
		name := a.keyLabel(h.Key)
		w := width(h)
		if x+w > c.W() {
			break
		}
		id := "key:" + h.Key
		bg := th.Panel
		if a.hover == id {
			bg = th.Raised
		}
		c.Sub(x, 0, w, 1).Fill(bg)
		c.Draw(x+1, 0, name, tui.FG(th.Accent).With(tui.Bold))
		c.Draw(x+2+tui.Width(name), 0, h.Label, tui.FG(th.Dim))
		c.Mark(id, x, 0, w, 1)
		x += w + 1
	}
}

func (a *App) keyLabel(k string) string {
	switch k {
	case "arrows":
		return "↑↓←→"
	case "up", "down":
		return "↑↓"
	case "left", "right":
		return "←→"
	case "enter":
		if a.St.Settings.PlainASCII {
			return "enter"
		}
		return "⏎"
	}
	if r, ok := strings.CutPrefix(k, "ctrl+"); ok {
		return "^" + strings.ToUpper(r)
	}
	if strings.HasPrefix(k, "f") && len(k) > 1 {
		return strings.ToUpper(k)
	}
	return k
}

func (a *App) drawToasts(c *tui.Canvas) {
	y := 1
	for _, t := range a.toasts {
		rows := tui.WrapText(t.text, 44)
		w := 0
		for _, r := range rows {
			w = max(w, tui.Width(r))
		}
		box := c.Sub(c.W()-w-5, y, w+4, len(rows)+2)
		box.Fill(a.th.Raised)
		col := map[art.Mood]tui.Color{art.Happy: a.th.Good, art.Worried: a.th.Warn}[t.style]
		if col == 0 {
			col = a.th.Accent
		}
		in := box.Frame("", tui.FG(col), tui.Style{})
		for i, r := range rows {
			in.Draw(1, i, r, tui.FG(a.th.Text))
		}
		y += len(rows) + 2
	}
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
