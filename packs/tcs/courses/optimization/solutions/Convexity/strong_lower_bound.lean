import Convexity.line_derivative
import Mathlib.Analysis.Convex.Strong

/- # Strong convexity

  A convex function may be flat. A strongly convex one must curve upwards at
  least as fast as a parabola. The definition adds a bonus to the chord:

      f ((1-t)x + ty) ≤ (1-t) f x + t f y - (1-t) t · (μ/2) ‖x - y‖²

  In Lean this is `StrongConvexOn s μ f`, and `hf.2` is that inequality. Run the
  argument of "The tangent lies below" again and the bonus survives the limit:

      f y  ≥  f x + ⟪∇f x, y - x⟫ + (μ/2) ‖y - x‖²

  So a parabola fits under the graph at every point. This is what will turn a
  1/T rate into an exponential one.

  Useful facts:
  - `hf.2 hx hy ha hb hab : f (a • x + b • y) ≤
       a • f x + b • f y - a * b * (μ / 2 * ‖x - y‖^2)`
  - `norm_sub_rev x y : ‖x - y‖ = ‖y - x‖`
  - `inner_gradient_left hd : inner ℝ (∇ f x) d = fderiv ℝ f x d`

  TODO: as before, the limit is set up and `t` is a small step. Prove the
  inequality for that `t` from `hf.2`, then derive the gradient form.
-/

open Filter Topology
open scoped Gradient

theorem strong_lower_fderiv {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]
    {f : E → ℝ} {s : Set E} {μ : ℝ} (hf : StrongConvexOn s μ f) {x y : E}
    (hx : x ∈ s) (hy : y ∈ s) (hd : DifferentiableAt ℝ f x) :
    f x + fderiv ℝ f x (y - x) + μ / 2 * ‖y - x‖^2 ≤ f y := by
  have hline : HasDerivAt (fun t : ℝ => f (x + t • (y - x))) (fderiv ℝ f x (y - x)) 0 := by
    simpa using line_derivative (d := y - x) (t := 0) (by simpa using hd)
  -- the right side of the inequality for `t`, and its limit as `t → 0`
  have hright : Tendsto (fun t : ℝ => f y - f x - (1 - t) * (μ / 2 * ‖y - x‖^2)) (𝓝[>] 0)
      (𝓝 (f y - f x - (1 - 0) * (μ / 2 * ‖y - x‖^2))) :=
    (Continuous.tendsto (by fun_prop) 0).mono_left nhdsWithin_le_nhds
  have key : fderiv ℝ f x (y - x) ≤ f y - f x - (1 - 0) * (μ / 2 * ‖y - x‖^2) := by
    apply le_of_tendsto_of_tendsto hline.tendsto_slope_zero_right hright
    filter_upwards [Ioo_mem_nhdsGT (zero_lt_one' ℝ)] with t ht
    simp only [zero_add, zero_smul, add_zero, smul_eq_mul]
    rw [inv_mul_le_iff₀ ht.1]
    have e : (1 - t) • x + t • y = x + t • (y - x) := by module
    -- goal: f (x + t • (y - x)) - f x
    --         ≤ t * (f y - f x - (1 - t) * (μ / 2 * ‖y - x‖^2))
    have h := hf.2 hx hy (sub_nonneg.2 ht.2.le) ht.1.le (by ring)
    rw [e, norm_sub_rev x y] at h
    simp only [smul_eq_mul] at h
    linarith
  linarith

theorem strong_lower_bound {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]
    [CompleteSpace E] {f : E → ℝ} {s : Set E} {μ : ℝ} (hf : StrongConvexOn s μ f)
    {x y : E} (hx : x ∈ s) (hy : y ∈ s) (hd : DifferentiableAt ℝ f x) :
    f x + inner ℝ (∇ f x) (y - x) + μ / 2 * ‖y - x‖^2 ≤ f y := by
  rw [inner_gradient_left hd]
  exact strong_lower_fderiv hf hx hy hd
