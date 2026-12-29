-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Mathlib.Tactic

/- # Every way it could be true

  `or_elim` is proof by cases, written as a theorem: if `r` follows from `p`,
  and `r` follows from `q`, then `r` follows from `p ∨ q`.

           p ──hp──▶ r
      p ∨ q
           q ──hq──▶ r

  The last one says that a true statement is not false. The converse,
  `¬¬p → p`, needs classical logic. This direction does not.

  TODO: prove all three.
-/

theorem or_elim (p q r : Prop) (h : p ∨ q) (hp : p → r) (hq : q → r) : r := by
  cases h with
  | inl hp' =>
    exact hp hp'
  | inr hq' =>
    exact hq hq'

theorem iff_intro (p q : Prop) (h1 : p → q) (h2 : q → p) : p ↔ q := by
  constructor
  · exact h1
  · exact h2

theorem my_not_not_intro (p : Prop) : p → ¬¬p := by
  intro hp hnp
  exact hnp hp
