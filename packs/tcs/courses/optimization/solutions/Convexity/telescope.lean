import Voyage.Prelude

/- # Telescoping sums

  A regret proof bounds each round by "potential before minus potential after".
  Add up the rounds and everything in the middle cancels:

      (a₀ - a₁) + (a₁ - a₂) + (a₂ - a₃)  =  a₀ - a₃

  In Lean `∑ t ∈ range T, f t` adds `f 0, f 1, ..., f (T-1)`: `range T` stops
  one short of `T`. So the last difference in the sum is `a (T-1) - a T`.

  Useful fact:
  - `sum_range_succ f n :
       ∑ t ∈ range (n + 1), f t = ∑ t ∈ range n, f t + f n`

  Mathlib's own name for this mission is `Finset.sum_range_sub'`.

  TODO: the induction is set up. Prove the empty sum (`simp` can do it), then
  the step, where `ih` is the statement for `n`.
-/

open Finset

theorem telescope (a : ℕ → ℝ) (T : ℕ) :
    ∑ t ∈ range T, (a t - a (t + 1)) = a 0 - a T := by
  induction T with
  | zero =>
    simp
  | succ n ih =>
    rw [sum_range_succ, ih]
    ring
