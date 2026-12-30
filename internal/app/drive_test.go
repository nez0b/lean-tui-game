package app

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/content"
	"leanvoyage/internal/curriculum"
	"leanvoyage/internal/engine"
	"leanvoyage/internal/game"
	"leanvoyage/internal/lean"
	"leanvoyage/internal/tui"
)

// script stands in for Lean: it records what it is asked and answers a check
// with the next verdict.
type script struct {
	out      chan any
	shown    map[string]string
	asked    []lean.Pos
	traced   []string
	verdicts []lean.Result
	err      error
	rested   int
}

func newScript() *script { return &script{out: make(chan any, 256), shown: map[string]string{}} }

func (s *script) Show(_ *curriculum.Pack, id, text string)  { s.shown[id] = text }
func (s *script) Ask(_ string, p lean.Pos)                  { s.asked = append(s.asked, p) }
func (s *script) Trace(_ *curriculum.Pack, id, text string) { s.traced = append(s.traced, id) }
func (s *script) Rest()                                     { s.rested++ }
func (s *script) Out() <-chan any                           { return s.out }
func (s *script) Close()                                    {}
func (s *script) Check(context.Context, *curriculum.Mission, string) (lean.Result, error) {
	if s.err != nil {
		return lean.Result{}, s.err
	}
	if len(s.verdicts) == 0 {
		return lean.Result{Outcome: lean.Passed}, nil
	}
	r := s.verdicts[0]
	s.verdicts = s.verdicts[1:]
	return r, nil
}

// drive plays the game in a test: it presses keys, moves the clock and runs the
// commands the game asks for.
type drive struct {
	*testing.T
	a    *App
	now  time.Time
	quit bool
	ran  []string // names of programs that would have been started
}

// tempRoot is a copy of the project where only the player's files are real.
func tempRoot(t testing.TB) string {
	real, err := curriculum.FindRoot()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	packs, _ := filepath.Glob(filepath.Join(real, "packs", "*"))
	for _, p := range packs {
		dir := filepath.Join(root, "packs", filepath.Base(p))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		entries, _ := os.ReadDir(p)
		for _, e := range entries {
			if e.Name() != "workspace" {
				if err := os.Symlink(filepath.Join(p, e.Name()), filepath.Join(dir, e.Name())); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	return root
}

func start(t *testing.T, eng Lean) *drive {
	t.Helper()
	root := tempRoot(t)
	cat, err := curriculum.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	lib, err := content.Load()
	if err != nil {
		t.Fatal(err)
	}
	if eng == nil {
		eng = newScript()
	}
	d := &drive{T: t, now: time.Date(2026, 3, 14, 15, 9, 26, 0, time.UTC)}
	d.a = New(cat, lib, game.New(), game.SavePath(root), "", eng)
	d.a.Now = func() time.Time { return d.now }
	d.a.begin, d.a.manual = d.now, true
	d.a.w, d.a.h = 120, 36
	d.do(d.a.Init())
	d.wait(100 * time.Millisecond)
	return d
}

// do runs a command and everything that follows from it.
func (d *drive) do(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	if msg == nil {
		return
	}
	if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeOf(tea.Cmd(nil)) { // batch or sequence
		for i := range v.Len() {
			d.do(v.Index(i).Interface().(tea.Cmd))
		}
		return
	}
	switch msg.(type) {
	case tea.QuitMsg:
		d.quit = true
		return
	}
	name := reflect.TypeOf(msg).String()
	if strings.Contains(name, "execMsg") {
		d.ran = append(d.ran, name)
		return
	}
	d.send(msg)
}

func (d *drive) send(msg tea.Msg) {
	_, cmd := d.a.Update(msg)
	d.a.Frame() // a real screen is drawn between messages
	d.do(cmd)
}

// wait lets time pass in steps like the real clock.
func (d *drive) wait(t time.Duration) {
	for ; t > 0; t -= 100 * time.Millisecond {
		d.now = d.now.Add(100 * time.Millisecond)
		d.send(tickMsg{})
	}
}

// press sends keys by name.
func (d *drive) press(names ...string) {
	for _, n := range names {
		k := Key{Name: n}
		if len([]rune(n)) == 1 {
			k.Text = n
		}
		if n == "space" {
			k.Text = " "
		}
		d.send(k)
	}
}

// write types text.
func (d *drive) write(text string) {
	for _, r := range text {
		switch r {
		case '\n':
			d.press("enter")
		case ' ':
			d.press("space")
		default:
			d.press(string(r))
		}
	}
}

// click presses the mouse in the middle of an area.
func (d *drive) click(id string) {
	d.Helper()
	d.a.Frame()
	for i := len(d.a.zones) - 1; i >= 0; i-- {
		if z := d.a.zones[i]; z.ID == id {
			x, y := z.X+z.W/2, z.Y+z.H/2
			if got, _, _ := tui.Hit(d.a.zones, x, y); got != id {
				x, y = z.X, z.Y
			}
			d.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			d.send(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
			return
		}
	}
	d.Fatalf("no area %q on this page:\n%s", id, d.text())
}

func (d *drive) text() string { return d.a.Frame().Plain() }

func (d *drive) see(words ...string) {
	d.Helper()
	text := d.text()
	for _, w := range words {
		if !strings.Contains(text, w) {
			d.Fatalf("%q is not on the screen:\n%s", w, text)
		}
	}
}

func (d *drive) notSee(words ...string) {
	d.Helper()
	text := d.text()
	for _, w := range words {
		if strings.Contains(text, w) {
			d.Fatalf("%q should not be on the screen:\n%s", w, text)
		}
	}
}

// on reports the kind of page on top, for example "mission".
func (d *drive) on() string {
	return strings.TrimPrefix(reflect.TypeOf(d.a.top()).String(), "*app.")
}

func (d *drive) want(page string) {
	d.Helper()
	if d.on() != page {
		d.Fatalf("on page %q, want %q:\n%s", d.on(), page, d.text())
	}
}

// quiet turns stories off, for tests about other things.
func (d *drive) quiet() *drive { d.a.St.Settings.SkipStory = true; return d }

func (d *drive) open(key string) *mission {
	d.Helper()
	m := d.a.Cat.Mission(key)
	if m == nil {
		d.Fatalf("no mission %q", key)
	}
	d.a.St.Settings.NoLocks = true
	d.do(d.a.goTo(m))
	d.want("mission")
	return d.a.top().(*mission)
}

// listen delivers messages from a real engine until ready says so.
func (d *drive) listen(what string, ready func() bool) {
	d.Helper()
	deadline := time.After(60 * time.Second)
	for !ready() {
		select {
		case m := <-d.a.Lean.Out():
			d.send(engineMsg{m})
		case <-time.After(50 * time.Millisecond):
			d.wait(100 * time.Millisecond)
		case <-deadline:
			d.Fatalf("waited too long for %s:\n%s", what, d.text())
		}
	}
}

// shot saves the screen as a page for a browser when SHOTS names a folder.
func (d *drive) shot(name string) {
	d.Helper()
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, name+".html"), []byte(d.a.Frame().HTML(d.a.St.Settings.PlainASCII)), 0o644); err != nil {
			d.Fatal(err)
		}
	}
}

// needMathlib skips a test where only the courses without Mathlib are set up.
func needMathlib(t *testing.T) {
	if _, err := os.Stat("../../packs/tcs/.lake/build/lib/lean"); err != nil {
		t.Skip("needs the Mathlib courses: scripts/setup.sh")
	}
}

func realEngine(t *testing.T) Lean {
	if testing.Short() {
		t.Skip("needs Lean")
	}
	e := engine.New()
	t.Cleanup(e.Close)
	return e
}
