import Voyage.Prelude
import Mathlib.Analysis.Convex.Jensen

/- # Jensen for an average

  Optimizers often return the average of the points they visited. For a convex
  function that is never a bad idea:

      f ( (x₀ + ... + x_{T-1}) / T )  ≤  ( f x₀ + ... + f x_{T-1} ) / T

  Convexity is this statement for two points with any weights. Jensen's
  inequality extends it to any finite weighted average, and Mathlib has it:

  - `ConvexOn.map_sum_le : ConvexOn ℝ s f →
       (∀ t ∈ I, 0 ≤ w t) →  ∑ t ∈ I, w t = 1  →  (∀ t ∈ I, x t ∈ s) →
       f (∑ t ∈ I, w t • x t) ≤ ∑ t ∈ I, w t • f (x t)`

  The three arrows in the middle are three proofs you must supply: weights are
  nonnegative, weights add to one, points lie in `s`.

  Useful facts:
  - a proof of `∀ t ∈ I, P t` is a function `fun t ht => ...`; write `_` for a
    name you do not need
  - `positivity` proves goals such as `0 ≤ 1 / (T : ℝ)`
  - `simp [hT']` proves that `T` copies of `1 / T` add to one

  TODO: the average is already rewritten as a weighted sum. Apply
  `hf.map_sum_le` with its three arguments.
-/

open Finset

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem jensen_average {f : E → ℝ} {s : Set E} (hf : ConvexOn ℝ s f) {x : ℕ → E}
    (hx : ∀ t, x t ∈ s) {T : ℕ} (hT : 0 < T) :
    f ((1 / T : ℝ) • ∑ t ∈ range T, x t) ≤ (1 / T : ℝ) * ∑ t ∈ range T, f (x t) := by
  have hT' : (T : ℝ) ≠ 0 := by positivity
  rw [smul_sum, mul_sum]
  exact hf.map_sum_le (fun t _ => by positivity) (by simp [hT']) (fun t _ => hx t)
