import Descent.sufficient_decrease
import Descent.gradient_dominates

/- # Every step shrinks the gap

  Two facts, one conclusion:

      progress:   f x⁺  ≤  f x - ‖∇f x‖²/(2L)
      strength:   ‖∇f x‖²  ≥  2μ (f x - f u)

  The further you are from optimal, the bigger the gradient; the bigger the
  gradient, the bigger the drop. Together,

      f x⁺ - f u  ≤  (1 - μ/L) (f x - f u).

  Each step removes a fixed *fraction* of the gap. Compare the 1/T proof, where
  each step only drew on a fixed budget.

  Useful facts:
  - `sufficient_decrease hLpos hd hL x :
       f (x - (1 / L) • ∇ f x) ≤ f x - 1 / (2 * L) * ‖∇ f x‖^2`
  - `gradient_dominates hμ hf hd x u : 2 * μ * (f x - f u) ≤ ‖∇ f x‖^2`
  - `gcongr` multiplies an inequality by the positive number `1 / (2 * L)`; it
    finds a matching hypothesis such as `h2` on its own

  TODO: state both facts, scale the second by `1 / (2 * L)`, tidy it with `e`.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem contraction {f : E → ℝ} {μ L : ℝ} (hμ : 0 < μ) (hLpos : 0 < L)
    (hf : StrongConvexOn Set.univ μ f) (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖) (x u : E) :
    f (x - (1 / L) • ∇ f x) - f u ≤ (1 - μ / L) * (f x - f u) := by
  have e : 1 / (2 * L) * (2 * μ * (f x - f u)) = μ / L * (f x - f u) := by field_simp
  have h1 := sufficient_decrease hLpos hd hL x
  have h2 := gradient_dominates hμ hf hd x u
  have h3 : 1 / (2 * L) * (2 * μ * (f x - f u)) ≤ 1 / (2 * L) * ‖∇ f x‖^2 := by gcongr
  rw [e] at h3
  linarith
