-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Mathlib.Tactic

/- # Arrows and pairs

  Implications compose like functions:

        h1        h2
      p ───▶ q  ───▶ r

  You can read the proof forwards, as `h2 (h1 hp)`, or build it backwards with
  `apply`. Both are fine. Try the one you did not use last time.

  TODO: prove all four.
-/

theorem imp_trans (p q r : Prop) (h1 : p → q) (h2 : q → r) : p → r := by
  intro hp
  exact h2 (h1 hp)

theorem and_intro (p q : Prop) (hp : p) (hq : q) : p ∧ q := by
  constructor
  · exact hp
  · exact hq

theorem and_left (p q : Prop) (h : p ∧ q) : p := by
  exact h.1

theorem or_left (p q : Prop) (hp : p) : p ∨ q := by
  left
  exact hp
