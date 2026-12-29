import Voyage.Optimization.Game

/- # The simplex is a legal playground

  We want to run projected gradient descent on the simplex. The regret theorem
  asks for a closed convex set with a finite diameter. Check all three.

  One wrinkle of types. `stdSimplex ℝ ι` is a set of plain functions `ι → ℝ`, and
  those carry the max norm, which has no inner product. The same vectors with
  the usual length live in `EuclideanSpace ℝ ι`. So this course defines

      simplexE ι  =  { x : EuclideanSpace ℝ ι | x.ofLp ∈ stdSimplex ℝ ι }

  where `x.ofLp` is the plain function behind `x`. Going back is `WithLp.toLp 2`.

  For the size: every coordinate is between 0 and 1, so `p² ≤ p`, and

      ‖x‖²  =  Σ x_i²  ≤  Σ x_i  =  1.

  Two points of norm at most 1 are at most 2 apart. (The true diameter is √2.
  The constant does not matter here.)

  Useful facts:
  - `isClosed_stdSimplex ι : IsClosed (stdSimplex ℝ ι)`
  - `IsClosed.preimage : Continuous f → IsClosed s → IsClosed (f ⁻¹' s)`, which
    you can write as `hs.preimage hf`; and `PiLp.continuous_ofLp 2 _` says that
    `x ↦ x.ofLp` is continuous
  - `convex_stdSimplex ℝ ι : Convex ℝ (stdSimplex ℝ ι)`
  - `norm_sub_le x y : ‖x - y‖ ≤ ‖x‖ + ‖y‖`

  TODO: four short gaps, one per fact.
-/

open Finset

variable {ι : Type*} [Fintype ι]

theorem simplexE_closed : IsClosed (simplexE ι) := by
  sorry

theorem simplexE_convex : Convex ℝ (simplexE ι) := by
  intro x hx y hy a b ha hb hab
  sorry

theorem simplexE_norm {x : EuclideanSpace ℝ ι} (hx : x ∈ simplexE ι) : ‖x‖ ≤ 1 := by
  have hsq : ‖x‖^2 ≤ 1 := by
    rw [EuclideanSpace.norm_sq_eq, ← hx.2]
    apply sum_le_sum
    intro i _
    have h := mem_Icc_of_mem_stdSimplex hx i
    rw [Real.norm_eq_abs, sq_abs]
    -- `h.1 : 0 ≤ x.ofLp i` and `h.2 : x.ofLp i ≤ 1`
    sorry
  exact le_of_sq_le_sq (by simpa using hsq) zero_le_one

theorem simplexE_diam {x y : EuclideanSpace ℝ ι} (hx : x ∈ simplexE ι)
    (hy : y ∈ simplexE ι) : ‖x - y‖ ≤ 2 := by
  sorry
