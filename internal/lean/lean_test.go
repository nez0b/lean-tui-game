package lean

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	envMu sync.Mutex
	envs  = map[string]*Env{}
)

// packEnv finds a real pack, or skips the test on a machine without Lean.
func packEnv(t *testing.T, name string) *Env {
	t.Helper()
	envMu.Lock()
	defer envMu.Unlock()
	if envs[name] == nil {
		dir, _ := filepath.Abs("../../packs/" + name)
		e, err := Resolve(context.Background(), dir)
		if err != nil {
			t.Skip(err)
		}
		envs[name] = e
	}
	return envs[name]
}

func TestColumnsRoundTrip(t *testing.T) {
	line := "a𝒞→⟨x⟩"
	for col := range []rune(line) {
		if got := fromUTF16(line, toUTF16(line, col)); got != col {
			t.Errorf("column %d came back as %d", col, got)
		}
	}
	if toUTF16(line, 2) != 3 {
		t.Error("𝒞 must count as two units")
	}
}

func TestParseGoal(t *testing.T) {
	g := ParseGoal("case succ.inl\nm n : Nat\nh : m =\n    n\nk : Nat := m + 1\n⊢ m + 1 =\n    n + 1")
	want := []Hyp{{Names: "m n", Type: "Nat"}, {Names: "h", Type: "m =\n    n"}, {Names: "k", Type: "Nat", Value: "m + 1"}}
	if g.Case != "succ.inl" || !reflect.DeepEqual(g.Hyps, want) || g.Target != "m + 1 =\n    n + 1" {
		t.Errorf("%+v", g)
	}
}

func TestCheckOutcomes(t *testing.T) {
	e := packEnv(t, "core")
	contract := "example : ∀ (p : Prop), p → p := @t\n#print axioms t\n"
	hello := "hello\n"
	cases := []struct {
		name string
		task Task
		want Outcome
	}{
		{"right", Task{Source: "theorem t (p : Prop) (h : p) : p := h", Contracts: contract}, Passed},
		{"sorry", Task{Source: "theorem t (p : Prop) (h : p) : p := sorry", Contracts: contract}, Unfinished},
		{"silenced sorry", Task{Source: "set_option warn.sorry false in\ntheorem t (p : Prop) (h : p) : p := sorry", Contracts: contract}, Unfinished},
		{"error", Task{Source: "theorem t (p : Prop) (h : p) : p := hh", Contracts: contract}, Broken},
		{"error beats sorry", Task{Source: "theorem a : True := sorry\ntheorem t (p : Prop) (h : p) : p := hh"}, Broken},
		{"changed statement", Task{Source: "theorem t (p : Prop) (h : p ∧ p) : p := h.1", Contracts: contract}, OffTask},
		{"deleted theorem", Task{Source: "", Contracts: contract}, OffTask},
		{"own axiom", Task{Source: "axiom cheat (p : Prop) : p\ntheorem t (p : Prop) (_ : p) : p := cheat p", Contracts: contract}, Smuggled},
		{"supplied axiom", Task{Source: "axiom cheat (p : Prop) : p\ntheorem t (p : Prop) (_ : p) : p := cheat p", Axioms: []string{"cheat"}, Contracts: contract}, Passed},
		{"native_decide", Task{Source: "theorem t : 10 < 20 := by native_decide", Contracts: "#print axioms t"}, Smuggled},
		{"failed test", Task{Source: "def two := 3", Tests: "#guard two == 2"}, OffTask},
		{"program", Task{Source: "def main : IO Unit := IO.println \"hello\"", ExpectedOutput: &hello}, Passed},
		{"wrong words", Task{Source: "def main : IO Unit := IO.println \"hullo\"", ExpectedOutput: &hello}, WrongOutput},
		{"program throws", Task{Source: "def main : IO Unit := throw (IO.userError \"boom\")", ExpectedOutput: &hello}, WrongOutput},
	}
	limit := make(chan struct{}, 4)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			limit <- struct{}{}
			defer func() { <-limit }()
			if r := e.Check(context.Background(), c.task); r.Outcome != c.want {
				t.Errorf("got %v, want %v: %+v", r.Outcome, c.want, r)
			}
		})
	}
}

func TestCheckPointsAtTheRightCharacter(t *testing.T) {
	e := packEnv(t, "core")
	r := e.Check(context.Background(), Task{Source: "theorem t (𝒞 : Prop) (h : 𝒞) : 𝒞 := by\n  exact oops"})
	if len(r.Diagnostics) != 1 || r.Diagnostics[0].Start != (Pos{1, 8}) || r.Diagnostics[0].End != (Pos{1, 12}) {
		t.Fatalf("%+v", r.Diagnostics)
	}
	r = e.Check(context.Background(), Task{Source: "def two := 3", Tests: "-- a\n#guard two == 2"})
	if len(r.CheckDiagnostics) != 1 || r.CheckDiagnostics[0].Start.Line != 1 {
		t.Fatalf("check errors should be numbered within the checks: %+v", r.CheckDiagnostics)
	}
}

func TestMemoryCap(t *testing.T) {
	for set, want := range map[string]int{"": 6000, "2500": 2500, "lots": 6000, "-1": 6000, "0": 6000} {
		t.Setenv("VOYAGE_LEAN_MB", set)
		if got := memoryCap(); got != want {
			t.Errorf("VOYAGE_LEAN_MB=%q gives %d MB, want %d", set, got, want)
		}
	}
}

func TestRunawaysAreStopped(t *testing.T) {
	e := *packEnv(t, "core")
	e.MemoryMB, e.Timeout = 1500, 20*time.Second
	began := time.Now()
	r := e.Check(context.Background(), Task{Source: "#eval (List.replicate 900000000 7).length"})
	if r.Outcome != Stopped || !strings.Contains(r.Detail, "memory") {
		t.Fatalf("memory: %+v", r)
	}
	if d := time.Since(began); d > 15*time.Second {
		t.Errorf("took %s to stop a memory hog", d)
	}
	e.Timeout = time.Second
	r = e.Check(context.Background(), Task{Source: "partial def spin (n : Nat) : Nat := spin (n + 1)\n#eval spin 0"})
	if r.Outcome != Stopped || !strings.Contains(r.Detail, "still working") {
		t.Fatalf("time: %+v", r)
	}
}

func TestLiveGoals(t *testing.T) {
	for _, c := range []struct{ pack, path, line string }{
		{"core", "courses/intro/exercises/10_tactics/tactics1.lean", "sorry"},
		{"tcs", "courses/optimization/exercises/Regret/ogd_step.lean", "sorry"},
	} {
		t.Run(c.pack, func(t *testing.T) {
			e := packEnv(t, c.pack)
			raw, err := os.ReadFile(filepath.Join(e.Dir, c.path))
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			s, err := e.Start(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			go func() { // the UI always drains events; so must a test
				for range s.Events() {
				}
			}()
			if _, err := s.Open("Mission", string(raw)); err != nil {
				t.Fatal(err)
			}
			lines, at := strings.Split(string(raw), "\n"), Pos{}
			for i, l := range lines {
				if strings.TrimSpace(l) == c.line {
					at = Pos{i, strings.Index(l, c.line)}
					break
				}
			}
			began := time.Now()
			g, err := s.Goal(ctx, at)
			if err != nil || !g.InProof || len(g.Goals) != 1 || g.Goals[0].Target == "" {
				t.Fatalf("%+v %v", g, err)
			}
			first := time.Since(began)
			began = time.Now()
			_ = s.Change(string(raw) + "\n")
			if g, err = s.Goal(ctx, at); err != nil || len(g.Goals) != 1 {
				t.Fatalf("after an edit: %+v %v", g, err)
			}
			t.Logf("first goal %s, after an edit %s: %s", first.Round(time.Millisecond), time.Since(began).Round(time.Millisecond), g.Goals[0].Target)
			doc, err := s.Hover(ctx, at)
			if err != nil || doc == "" {
				t.Errorf("hover: %q %v", doc, err)
			}
		})
	}
}
