package lean

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTacticSpan(t *testing.T) {
	for line, want := range map[string][2]int{
		"  intro h": {2, 9}, "": {0, 0}, "  · exact h  ": {4, 11}, "  | zero => rfl": {12, 15},
		"  | zero =>": {11, 11}, "  · · simp": {6, 10}, "  case succ n ih => omega": {20, 25}, "∀": {0, 1},
	} {
		if a, b := tacticSpan(line); [2]int{a, b} != want {
			t.Errorf("%q: %d,%d want %v", line, a, b, want)
		}
	}
}

func TestTraceShowsEveryMove(t *testing.T) {
	env := packEnv(t, "core")
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	srv, err := env.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go func() {
		for range srv.Events() {
		}
	}()
	text := "theorem t (p q : Prop) (hp : p) (hq : q) : p ∧ q := by\n  constructor\n  · exact hp\n  · exact hq\n\ndef x := 1\n"
	if _, err := srv.Open("trace", text); err != nil {
		t.Fatal(err)
	}
	steps, err := srv.Trace(ctx, text, text)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("%d steps: %+v", len(steps), steps)
	}
	if s := steps[0]; s.Text != "constructor" || len(s.Before) != 1 || len(s.After) != 2 {
		t.Errorf("%+v", s)
	}
	if s := steps[2]; s.Line != 3 || len(s.Before) != 1 || len(s.After) != 0 {
		t.Errorf("%+v", s)
	}
}

// A tactic that opens cases or a block shows the goals it hands down, and one
// that goes on below is a single step.
func TestTraceNested(t *testing.T) {
	env := packEnv(t, "core")
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	srv, err := env.Start(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer srv.Close()
	go func() {
		for range srv.Events() {
		}
	}()
	for _, x := range []struct {
		name, text string
		want       []string // text of a step -> its goals afterwards, conclusions only
	}{
		{"induction", "example (n : Nat) : 0 + n = n := by\n  induction n with\n  | zero => rfl\n  | succ k ih =>\n    rw [← Nat.add_assoc]\n    rw [ih]\n",
			[]string{"induction n with > 0 + 0 = 0 ; 0 + (k + 1) = k + 1", "| zero => rfl >", "rw [← Nat.add_assoc] > 0 + k + 1 = k + 1", "rw [ih] >"}},
		{"calc", "example (a b c : Nat) (h : a < b) (k : b ≤ c) : a < c + 1 := by\n  calc a < b := h\n    _ ≤ c := k\n    _ < c + 1 := by\n      exact Nat.lt_succ_self c\n",
			[]string{"calc a < b := h\n    _ ≤ c := k\n    _ < c + 1 := by > c < c + 1", "exact Nat.lt_succ_self c >"}},
		{"have", "example (p q : Prop) (hp : p) (h : p → q) : q := by\n  have hq : q := by\n    apply h\n    exact hp\n\n  -- done\n  exact\n    hq\n",
			[]string{"have hq : q := by > q", "apply h > p", "exact hp >", "exact\n    hq >"}},
		{"oneline", "example (a : Nat) (h : 2 < a) : 0 < a ∧ 1 < a := by\n  have k : 0 < a := by omega\n  constructor\n  · exact k\n  · omega\n",
			[]string{"have k : 0 < a := by omega > 0 < a ∧ 1 < a", "constructor > 0 < a ; 1 < a", "· exact k >", "· omega >"}},
		{"nested", "example (p q : Prop) (h : p ∨ q) (k : p ∧ p ∨ q) : q ∨ p := by\n  cases h with\n  | inl a =>\n    cases k with\n    | inl b => exact Or.inr a\n    | inr c => exact Or.inl c\n  | inr b => exact Or.inl b\n",
			[]string{"cases h with > q ∨ p ; q ∨ p", "cases k with > q ∨ p ; q ∨ p", "| inl b => exact Or.inr a >", "| inr c => exact Or.inl c >", "| inr b => exact Or.inl b >"}},
	} {
		if _, err := srv.Open(x.name, x.text); err != nil {
			t.Fatal(err)
		}
		steps, err := srv.Trace(ctx, x.text, strings.Replace(x.text, "-- done", "       ", 1))
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, s := range steps {
			var to []string
			for _, g := range s.After {
				_, goal, _ := strings.Cut(g, "⊢ ")
				to = append(to, goal)
			}
			got = append(got, strings.TrimSpace(s.Text+" > "+strings.Join(to, " ; ")))
		}
		if !slices.Equal(got, x.want) {
			t.Errorf("%s:\n got %q\nwant %q", x.name, got, x.want)
		}
	}
}
