-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Mathlib.Tactic

/- # Sigma notation

  Mathlib writes a finite sum as `∑ i ∈ s, f i`, where `s` is a finite set.
  `Finset.range (n + 1)` is the set {0, 1, ..., n}. Mind the off by one:

      Finset.range n        =  {0, 1, ..., n - 1}
      Finset.range (n + 1)  =  {0, 1, ..., n}

  To do induction on a sum, peel off the last term:

      ∑ i ∈ range (n + 1), f i   =   ∑ i ∈ range n, f i   +   f n

  Useful facts:
  - `Finset.sum_range_succ f n : ∑ x ∈ range (n + 1), f x = ∑ x ∈ range n, f x + f n`
  - `Nat.add_mul a b c : (a + b) * c = a * c + b * c`

  TODO: the base case is done. In the step, peel, distribute, use `ih`, and
  finish with algebra.
-/

open scoped BigOperators

theorem sum_range_id (n : Nat) :
    (∑ i ∈ Finset.range (n + 1), i) * 2 = n * (n + 1) := by
  induction n with
  | zero => simp
  | succ n ih =>
    rw [Finset.sum_range_succ, Nat.add_mul, ih]
    ring
