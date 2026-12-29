-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Mathlib.Tactic

/- # Warm-up

  Four quick ones, to find out which tool goes with which job.

      both sides compute to the same thing        rfl
      a routine simplification                    simp
      I have an equation h and want to use it     rw [h]
      I want an intermediate result               have hq : q := by ...

  After `rw [h]`, Lean tries `rfl` for you. That is why the goal can vanish.

  TODO: prove all four.
-/

theorem twoPlusTwoEqualsFour : 2 + 2 = 4 := by
  rfl

theorem add_zero_simp (n : Nat) : n + 0 = n := by
  simp

theorem rw_example (a b c : Nat) (h : a = b) : a + c = b + c := by
  rw [h]

theorem have_example (p q : Prop) (hp : p) (hpq : p → q) : q := by
  have hq : q := by
    exact hpq hp
  exact hq
