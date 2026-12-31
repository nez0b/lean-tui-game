package lean

import (
	"slices"
	"strings"
	"testing"
)

func TestHelpersAbove(t *testing.T) {
	h := &Helpers{Modules: map[string]Module{
		"A": {Parts: []Part{{Text: "axiom a : True"}}, Axioms: []string{"a"}},
		"B": {Imports: []string{"A"}, Parts: []Part{{Text: "def b := 1"}, {Text: "notation \"x\" => b", Grammar: true}, {Text: "def c := x"}}},
	}}
	above, rest, axioms := h.Above("import B\n\ntheorem t : True := a\n")
	if rest != "\n\ntheorem t : True := a\n" {
		t.Errorf("line numbers moved: %q", rest)
	}
	if !slices.Equal(axioms, []string{"a"}) {
		t.Errorf("axioms %q", axioms)
	}
	want := "voyage_block\naxiom a : True\ndef b := 1\nvoyage_done\nnotation \"x\" => b\nvoyage_block\ndef c := x\nvoyage_done\n"
	if got := strings.TrimPrefix(above, groupCommand); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	// An import nobody has stays for Lean to complain about.
	if _, rest, _ := h.Above("import Mathlib\n"); rest != "import Mathlib\n" {
		t.Errorf("unknown import became %q", rest)
	}
	if above, rest, _ := h.Above("def x := 1\n"); above != "" || rest != "def x := 1\n" {
		t.Errorf("a file without imports changed: %q %q", above, rest)
	}
}

// Whatever the policy is, the player must get an answer in the end.
func TestRecoverFromEnds(t *testing.T) {
	for _, tr := range []trouble{outOfStack, crashed} {
		tries := 1
		for recoverFrom(tr, tries) != giveUp {
			if tries++; tries > 10 {
				t.Fatalf("trouble %d is tried for ever", tr)
			}
		}
	}
}
