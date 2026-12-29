import Voyage.Prelude
import Mathlib.Analysis.Calculus.Gradient.Basic

/- # Gradients that move slowly

  Call `f` L-smooth if its gradient is L-Lipschitz:

      ‖∇f x - ∇f y‖  ≤  L ‖x - y‖      for all x and y

  Then the slope along any line cannot change quickly. After a time `t` in the
  direction `d`, the slope `⟪∇f, d⟫` has grown by at most `L t ‖d‖²`:

      ⟪∇f(x + t•d) - ∇f x, d⟫
        ≤  ‖∇f(x + t•d) - ∇f x‖ ‖d‖      (Cauchy-Schwarz)
        ≤  L ‖t•d‖ ‖d‖                   (L-smooth)
        =  L t ‖d‖²

  A `calc` block writes exactly such a chain, one justified step per line.

  Useful facts:
  - `real_inner_le_norm a b : inner ℝ a b ≤ ‖a‖ * ‖b‖`
  - `gcongr` reduces `a * c ≤ b * c` to `a ≤ b` when `0 ≤ c` is clear
  - `add_sub_cancel_left a b : a + b - a = b`
  - `norm_smul r a : ‖r • a‖ = ‖r‖ * ‖a‖`
  - `Real.norm_of_nonneg : 0 ≤ t → ‖t‖ = t`

  TODO: justify the three steps.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem gradient_gap {f : E → ℝ} {L : ℝ} (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖)
    (x d : E) {t : ℝ} (ht : 0 ≤ t) :
    inner ℝ (∇ f (x + t • d)) d - inner ℝ (∇ f x) d ≤ L * t * ‖d‖^2 := by
  rw [← inner_sub_left]
  calc inner ℝ (∇ f (x + t • d) - ∇ f x) d
      ≤ ‖∇ f (x + t • d) - ∇ f x‖ * ‖d‖ := by
        exact real_inner_le_norm _ _
    _ ≤ L * ‖(x + t • d) - x‖ * ‖d‖ := by
        gcongr
        exact hL _ _
    _ = L * t * ‖d‖^2 := by
        rw [add_sub_cancel_left, norm_smul, Real.norm_of_nonneg ht]
        ring
