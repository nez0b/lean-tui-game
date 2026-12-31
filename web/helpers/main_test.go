package main

import (
	"slices"
	"strings"
	"testing"
)

func TestPrepare(t *testing.T) {
	m, err := prepare(`import Base
/-- doc -/
namespace N
/- := -/
theorem t (h : a = b := by simp) : b = a := by
  exact h.symm -- done
notation "zz" => 5
def two : Nat := 2
theorem two_eq : two = 2
  | _ => rfl
end N
`)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(m.Imports, []string{"Base"}) || !slices.Equal(m.Axioms, []string{"N.t", "N.two_eq"}) {
		t.Errorf("imports %q, axioms %q", m.Imports, m.Axioms)
	}
	var all string
	for _, p := range m.Parts {
		if p.Grammar != strings.HasPrefix(p.Text, "notation") {
			t.Errorf("grammar is %v for %q", p.Grammar, p.Text)
		}
		all += p.Text + "\n"
	}
	if !strings.Contains(all, "axiom t (h : a = b := by simp) : b = a\n") || strings.Contains(all, "exact") || strings.Contains(all, "rfl") {
		t.Errorf("proofs are still there or statements are not:\n%s", all)
	}
	if _, err := prepare("strange thing\n"); err != nil {
		t.Logf("first line: %v", err)
	}
	if _, err := prepare("def a := 1\nstrange thing\n"); err == nil {
		t.Error("an unknown command went through")
	}
}

func TestCollect(t *testing.T) {
	h, err := collect("../../packs/core/courses")
	if err != nil {
		t.Fatal(err)
	}
	for name, m := range h.Modules {
		for _, p := range m.Parts {
			if strings.Contains(p.Text, "sorry") {
				t.Errorf("%s has a sorry", name)
			}
		}
	}
}
