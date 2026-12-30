package app

import (
	"os"
	"strings"
	"testing"
)

// These tests play with the real Lean, one server per test, at the same time.

// goal waits until the goal panel shows something.
func (d *drive) goal(words ...string) {
	d.Helper()
	d.listen("the goal "+strings.Join(words, ", "), func() bool {
		text := d.text()
		for _, w := range words {
			if !strings.Contains(text, w) {
				return false
			}
		}
		return true
	})
}

func TestPlayCore(t *testing.T) {
	t.Parallel()
	d := start(t, realEngine(t)).quiet()
	s := d.open(tactics1)
	d.goal("⊢ P → P")

	d.press("ctrl+s") // three sorries are not a proof
	d.want("mission")
	d.see("sorries left")

	d.write("intro h")
	d.goal("h : P", "⊢ P")
	d.press("enter")
	d.write("exact hh") // a slip
	d.goal("Error")
	d.press("ctrl+s")
	d.see("Lean stops at the marked line")
	d.press("backspace")
	d.goal("No goals")

	d.press("ctrl+n")
	d.write("intro _ hq")
	d.press("enter")
	d.write("exact hq")
	d.press("ctrl+s")
	d.see("One sorry left")
	d.goal("⊢ (P → Q) → (Q → R) → P → R")
	d.write(`intro hpq hqr hp
exact hqr (hpq hp)`)
	d.press("ctrl+s")
	d.want("reward")
	if r := d.a.St.Missions[tactics1]; r.Stars != 3 {
		t.Errorf("%d stars", r.Stars)
	}

	d.press("esc", "f3") // watch the proof just written
	d.want("replay")
	d.goal("⊢ P")
	d.press("end")
	d.see("exact hqr (hpq hp)")
	d.press("esc")

	// A changed statement compiles but does not count.
	easy := strings.Replace(s.text(), "(P → Q) → (Q → R) → P → R", "P → P → P → P", 1)
	easy = strings.Replace(easy, "exact hqr (hpq hp)", "exact hp", 1)
	if err := s.m.Write(easy); err != nil {
		t.Fatal(err)
	}
	d.wait(2e9)
	d.press("ctrl+s")
	d.want("mission")
	d.see("no longer what the")
}

func TestPlayOptimization(t *testing.T) {
	t.Parallel()
	needMathlib(t)
	d := start(t, realEngine(t)).quiet()
	d.open("optimization/Regret/ogd_step")
	d.goal("⊢ inner ℝ g (x - u)", "η : ℝ")
	d.write("rw [h, norm_sub_sq_real (x - u) (η • g), inner_smul_right, norm_smul, Real.norm_eq_abs, mul_pow, sq_abs, real_inner_comm g (x - u)]\n")
	d.goal("- 2 * (η * inner ℝ g")
	d.write("field_simp\nring")
	d.goal("No goals")
	d.press("ctrl+s")
	d.want("reward")
}

func TestPlayLab(t *testing.T) {
	t.Parallel()
	needMathlib(t)
	d := start(t, realEngine(t))
	d.do(d.a.home(newLab(d.a)))
	d.press("enter")
	d.write("two squares")
	d.press("enter")
	d.goal("⊢ 2 * (a * b) ≤ a ^ 2 + b ^ 2")
	d.write("nlinarith [sq_nonneg (a - b)]")
	d.goal("No goals")
	d.press("f3")
	d.want("replay")
	d.goal("⊢ 2 * (a * b)")
	d.press("esc", "esc")
	d.want("lab")
	_, m := d.a.packs()
	if raw, err := os.ReadFile(labDir(m) + "/two squares.lean"); err != nil || !strings.Contains(string(raw), "nlinarith") {
		t.Errorf("%s %v", raw, err)
	}
}
