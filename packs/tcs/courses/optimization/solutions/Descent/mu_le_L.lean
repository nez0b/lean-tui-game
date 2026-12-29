import Convexity.strong_lower_bound
import Convexity.descent_lemma

/- # The condition number

  A strongly convex and smooth function is squeezed between two parabolas that
  touch the graph at `x`:

      (μ/2)‖y - x‖²   ≤   f y - f x - ⟪∇f x, y - x⟫   ≤   (L/2)‖y - x‖²

  So `μ ≤ L`. The ratio `L/μ ≥ 1` is the condition number: how much steeper the
  steepest direction is than the flattest. The next rate is governed by
  `1 - μ/L`, and this mission shows that this number is not negative.

  One case has to be excluded: a space with a single point, where every
  inequality is `0 ≤ 0`. `[Nontrivial E]` says that `E` has two different points,
  and `exists_pair_ne` hands them to you.

  Useful facts:
  - `strong_lower_bound hf hx hy hd :
       f x + inner ℝ (∇ f x) (y - x) + μ / 2 * ‖y - x‖^2 ≤ f y`
  - `smooth_upper_bound hd hL x d :
       f (x + d) ≤ f x + inner ℝ (∇ f x) d + L / 2 * ‖d‖^2`
  - `add_sub_cancel x y : x + (y - x) = y`
  - `le_of_mul_le_mul_right : a * c ≤ b * c → 0 < c → a ≤ b`

  TODO: write down both bounds for the step from `x` to `y`, and compare.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem mu_le_L [Nontrivial E] {f : E → ℝ} {μ L : ℝ}
    (hf : StrongConvexOn Set.univ μ f) (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖) : μ ≤ L := by
  obtain ⟨x, y, hxy⟩ := exists_pair_ne E
  have h3 : 0 < ‖y - x‖^2 := by
    have := norm_pos_iff.2 (sub_ne_zero.2 hxy.symm)
    positivity
  have h1 := strong_lower_bound hf (Set.mem_univ x) (Set.mem_univ y) (hd x)
  have h2 := smooth_upper_bound hd hL x (y - x)
  rw [add_sub_cancel] at h2
  have h4 : μ / 2 ≤ L / 2 := le_of_mul_le_mul_right (by linarith) h3
  linarith
