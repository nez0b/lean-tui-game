package content

import "testing"

// Lean says "type mismatch" for a wrong value and for a wrong proof alike. The
// two need different advice.
func TestExplainMismatch(t *testing.T) {
	lib, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ has, wants, note string }{
		{"String", "Nat", "value-mismatch"},
		{"Option ?m.2", "List Nat", "value-mismatch"},
		{"ℕ", "ℝ", "value-mismatch"},
		{"a = b", "b = a", "type-mismatch"},
		{"Nat", "1 = 1", "type-mismatch"},
		{"P", "P → P", "type-mismatch"},
	} {
		msg := "Type mismatch\n  x\nhas type\n  " + c.has + "\nbut is expected to have type\n  " + c.wants
		if n := lib.Explain(msg); n == nil || n.ID != c.note {
			t.Errorf("%s for %s: explained by %+v, want %s", c.has, c.wants, n, c.note)
		}
	}
}
