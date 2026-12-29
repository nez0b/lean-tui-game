-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Mathlib.Tactic

/- # Why 0 + n = n needs a proof

  Addition is defined by recursion on its second argument:

      n + 0       = n              by definition
      n + (k + 1) = (n + k) + 1    by definition

  So `n + 0 = n` is true by `rfl`. But `0 + n = n` is not: Lean cannot unfold
  the definition until it knows whether `n` is zero. That takes induction.

      base    0 + 0 = 0
      step    given ih : 0 + n = n,   show 0 + (n + 1) = n + 1

  Useful fact:
  - `Nat.add_succ n m : n + succ m = succ (n + m)`

  TODO: close the base case and the step case.
-/

theorem zero_plus (n : Nat) : 0 + n = n := by
  induction n with
  | zero =>
    rfl
  | succ n ih =>
    rw [Nat.add_succ, ih]
