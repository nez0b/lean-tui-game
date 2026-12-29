import Convexity.strong_lower_bound

/- # Big gap, big gradient

  For a μ-strongly convex function, a point with a small gradient is nearly
  optimal:

      2μ (f x - f u)  ≤  ‖∇f x‖²        for every u

  This is the Polyak-Łojasiewicz inequality. To see it, start from the parabola
  under the graph:

      f u  ≥  f x + ⟪∇f x, u - x⟫ + (μ/2)‖u - x‖²

  The right side is smallest when `∇f x + μ(u - x) = 0`. Instead of minimising,
  complete the square, which is what Lean likes:

      0  ≤  ‖∇f x + μ(u - x)‖²
         =  ‖∇f x‖² + 2μ⟪∇f x, u - x⟫ + μ²‖u - x‖²

  Multiply the parabola bound by `2μ` and add.

  Useful facts:
  - `strong_lower_bound hf hx hu hd :
       f x + inner ℝ (∇ f x) (u - x) + μ / 2 * ‖u - x‖^2 ≤ f u`
  - `norm_add_sq_real a b : ‖a + b‖^2 = ‖a‖^2 + 2 * inner ℝ a b + ‖b‖^2`
  - `inner_smul_right`, `norm_smul`, `mul_pow`, `Real.norm_eq_abs`, `sq_abs`
  - `nlinarith` is `linarith` that also multiplies hypotheses together; here it
    must multiply your bound by `hμ : 0 < μ`

  TODO: state the parabola bound, expand the square in `h2`, combine.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem gradient_dominates {f : E → ℝ} {μ : ℝ} (hμ : 0 < μ)
    (hf : StrongConvexOn Set.univ μ f) (hd : Differentiable ℝ f) (x u : E) :
    2 * μ * (f x - f u) ≤ ‖∇ f x‖^2 := by
  have h2 : 0 ≤ ‖∇ f x + μ • (u - x)‖^2 := by positivity
  have h := strong_lower_bound hf (Set.mem_univ x) (Set.mem_univ u) (hd x)
  rw [norm_add_sq_real, inner_smul_right, norm_smul, mul_pow, Real.norm_eq_abs, sq_abs] at h2
  nlinarith
