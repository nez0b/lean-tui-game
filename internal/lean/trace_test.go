package lean

import (
	"context"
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
