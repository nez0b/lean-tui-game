package curriculum

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func load(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load("../..")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCoreCoursesAreComplete(t *testing.T) {
	c := load(t)
	want := map[string][2]int{"intro": {27, 65}, "nng": {9, 78}, "algebra": {10, 36}, "analysis": {10, 35}}
	seen := 0
	for id, w := range want {
		course := c.Course(id)
		n := 0
		for _, u := range course.Units {
			if len(u.Missions) == 0 {
				t.Errorf("%s has no missions", u.Key())
			}
			n += len(u.Missions)
		}
		if len(course.Units) != w[0] || n != w[1] {
			t.Errorf("%s: %d units, %d missions", id, len(course.Units), n)
		}
		seen += n
	}
	if seen != 214 {
		t.Errorf("%d missions in the original courses, want 214", seen)
	}
	for key := range bosses {
		if c.Mission(key) == nil {
			t.Errorf("boss %s does not exist", key)
		}
	}
	for _, m := range c.Missions() {
		if m.Title == "" || m.Hint == "" || m.Template == "" || m.Solution == "" {
			t.Errorf("%s lacks a title, hint, template or solution", m.Key())
		}
		for _, d := range m.Deps {
			if c.Mission(d) == nil {
				t.Errorf("%s depends on %s, which does not exist", m.Key(), d)
			}
		}
	}
}

func TestSplitLosesNothing(t *testing.T) {
	for _, m := range load(t).Missions() {
		s := Split(m.Template)
		if s.Prefix+s.Body != m.Template {
			t.Errorf("%s: the two parts do not add up to the file", m.Key())
		}
		if s.Lesson == "" {
			t.Errorf("%s: no lesson found", m.Key())
		}
		if strings.TrimSpace(s.Body) == "" || strings.HasPrefix(s.Body, "\n") {
			t.Errorf("%s: body starts badly: %.40q", m.Key(), s.Body)
		}
		if len(Holes(s.Prefix)) > 0 {
			t.Errorf("%s: a hole is hidden in the lesson part", m.Key())
		}
	}
}

func TestSplitCases(t *testing.T) {
	cases := []struct{ name, src, lesson, body string }{
		{"header", "/- # Title\n\n  Some text\n    code\n-/\n\ndef x := 1\n", "# Title\n\nSome text\n  code", "def x := 1\n"},
		{"after imports", "import A\n\nnamespace N\n\n/-\nHello\n-/\n  theorem t : True := by sorry", "Hello", "  theorem t : True := by sorry"},
		{"nested", "/- a /- b -/ c -/\nx", "a /- b -/ c", "x"},
		{"docstring first", "/-- doc -/\ndef x := 1", "", "/-- doc -/\ndef x := 1"},
		{"code first", "def x := 1\n/- note -/\n", "", "def x := 1\n/- note -/\n"},
		{"unclosed", "/- oops\ndef x := 1", "", "/- oops\ndef x := 1"},
		{"none", "def x := 1", "", "def x := 1"},
	}
	for _, c := range cases {
		if s := Split(c.src); s.Lesson != c.lesson || s.Body != c.body || s.Prefix+s.Body != c.src {
			t.Errorf("%s: %+v", c.name, s)
		}
	}
}

func TestHoles(t *testing.T) {
	src := "-- sorry\n/- sorry /- sorry -/ sorry -/ def a := sorry\ndef s := \"sorry \\\" sorry\"\ndef 𝒞 := sorry\ndef sorry' := sorry1"
	got := Holes(src)
	if len(got) != 2 || got[0] != (Hole{1, 39}) || got[1] != (Hole{3, 9}) {
		t.Errorf("%v", got)
	}
	if len([]rune(Code(src))) != len([]rune(src)) {
		t.Error("Code must keep every column")
	}
}

func TestNoCommandLineWordingLeft(t *testing.T) {
	c := load(t)
	var shown []string
	for _, course := range c.Courses {
		shown = append(shown, course.Welcome, course.Guide, course.Conclusion)
		for _, u := range course.Units {
			shown = append(shown, u.Guide)
			for _, m := range u.Missions {
				shown = append(shown, m.Lesson(), m.Hint, m.MoreHint)
			}
		}
	}
	for _, text := range shown {
		for _, bad := range []string{"lake exe", "lake env", "--more", "watch mode", "`watch`"} {
			if i := strings.Index(text, bad); i >= 0 {
				t.Errorf("still says %q: …%s…", bad, text[max(0, i-60):min(len(text), i+60)])
			}
		}
	}
	all := strings.Join(shown, "\n")
	for _, w := range wording {
		if !strings.Contains(all, w.new) {
			t.Errorf("replacement no longer matches the course text: %.60q", w.old)
		}
	}
}

func TestWorkspace(t *testing.T) {
	dir := t.TempDir()
	m := &Mission{Name: "m", Template: "start", Unit: &Unit{ID: "u", Course: &Course{ID: "c", Pack: &Pack{Dir: dir}}}}
	if got, err := m.Read(); err != nil || got != "start" {
		t.Fatalf("%q %v", got, err)
	}
	if err := m.Write("mine"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Read(); got != "mine" {
		t.Fatalf("%q", got)
	}
	if err := m.Reset(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Read(); got != "start" {
		t.Fatalf("%q", got)
	}
	old, err := os.ReadFile(m.Path() + ".2026-01-02-030405.old")
	if err != nil || string(old) != "mine" {
		t.Fatalf("the old attempt must be kept: %q %v", old, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(m.Path()), ".voyage-*")); len(left) > 0 {
		t.Errorf("temporary files left behind: %v", left)
	}
}
