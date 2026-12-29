import Convexity.convex_chord
import Convexity.line_derivative

/- # The tangent lies below

  The most used fact in convex optimization. A convex function lies above each
  of its tangents:

      f y  ≥  f x + ⟪∇f x, y - x⟫             f ╲        ╱
                                                ╲      ╱ ╱ tangent at x
                                                 ╲   ╱ ╱
                                                  ╲_●╱
                                                   ╱ x
  Why: by the chord inequality, for every `0 < t < 1`,

      (f (x + t•(y - x)) - f x) / t  ≤  f y - f x.

  The right side does not depend on `t`. Let `t → 0`: the left side becomes the
  derivative of `f` at `x` in the direction `y - x`.

  Two forms of the statement follow. The first uses the linear map `fderiv ℝ f x`
  and works for every norm. The second uses the gradient vector `∇ f x`, which
  needs an inner product and a complete space.

  Useful facts:
  - `convex_chord hf hx hy h0 h1 :
       f (x + t • (y - x)) ≤ f x + t * (f y - f x)`     (your mission)
  - `inner_gradient_left hd : inner ℝ (∇ f x) d = fderiv ℝ f x d`

  TODO: the limit argument is set up for you. `le_of_tendsto` says that a limit
  obeys a bound that holds near the limit, and `filter_upwards` picks a small
  `t` with `ht : 0 < t ∧ t < 1`. Prove the inequality for that `t`. Then derive
  the gradient form from the first one.
-/

open Filter Topology
open scoped Gradient

theorem first_order_fderiv {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]
    {f : E → ℝ} {s : Set E} (hf : ConvexOn ℝ s f) {x y : E} (hx : x ∈ s) (hy : y ∈ s)
    (hd : DifferentiableAt ℝ f x) :
    f x + fderiv ℝ f x (y - x) ≤ f y := by
  have hline : HasDerivAt (fun t : ℝ => f (x + t • (y - x))) (fderiv ℝ f x (y - x)) 0 := by
    simpa using line_derivative (d := y - x) (t := 0) (by simpa using hd)
  have key : fderiv ℝ f x (y - x) ≤ f y - f x := by
    apply le_of_tendsto hline.tendsto_slope_zero_right
    filter_upwards [Ioo_mem_nhdsGT (zero_lt_one' ℝ)] with t ht
    simp only [zero_add, zero_smul, add_zero, smul_eq_mul]
    rw [inv_mul_le_iff₀ ht.1]
    -- goal: f (x + t • (y - x)) - f x ≤ t * (f y - f x)
    have h := convex_chord hf hx hy ht.1.le ht.2.le
    linarith
  linarith

theorem first_order {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]
    [CompleteSpace E] {f : E → ℝ} {s : Set E} (hf : ConvexOn ℝ s f) {x y : E}
    (hx : x ∈ s) (hy : y ∈ s) (hd : DifferentiableAt ℝ f x) :
    f x + inner ℝ (∇ f x) (y - x) ≤ f y := by
  rw [inner_gradient_left hd]
  exact first_order_fderiv hf hx hy hd
