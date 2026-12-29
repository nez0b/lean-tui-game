-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Mathlib.Tactic

/- # Chaining facts

  Two ways to work backwards from the goal, and one to work forwards.

      rw [h]       h : a = b       replace a by b in the goal
      apply h      h : p → q       to show q, it is enough to show p
      have x : P   prove P first, keep it as x, then carry on

  `apply` runs the arrow in reverse, which feels odd for about a day:

      goal  q   ── apply h ──▶   goal  p

  TODO: three short proofs, one for each move.
-/

theorem rewrite_chain (a b c : Nat) (h1 : a = b) (h2 : b = c) : a = c := by
  rw [h1]
  exact h2

theorem apply_chain (p q : Prop) (h_imp : p → q) (h_p : p) : q := by
  apply h_imp
  exact h_p

theorem detour (p q r : Prop) (hp : p) (hpq : p → q) (hqr : q → r) : r := by
  have hq : q := by
    exact hpq hp
  exact hqr hq
