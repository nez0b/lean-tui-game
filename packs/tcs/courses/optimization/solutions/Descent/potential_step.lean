import Regret.ogd_step
import Regret.linearize_loss
import Descent.sufficient_decrease

/- # One step of the potential

  Two facts pull in opposite directions. With `x⁺ = x - (1/L)∇f x`:

      f x - f u   ≤  ⟪∇f x, x - u⟫                       (convexity)
                  =  (L/2)(‖x - u‖² - ‖x⁺ - u‖²) + ‖∇f x‖²/(2L)      (ogd_step)

      f x⁺        ≤  f x - ‖∇f x‖²/(2L)                  (the descent lemma)

  Add them. The gradient terms cancel exactly, which is why `1/L` is the right
  step:

      f x⁺ - f u  ≤  (L/2)‖x - u‖² - (L/2)‖x⁺ - u‖²

  The gap after the step is paid for by moving closer to `u`. The quantity
  `(L/2)‖x - u‖²` is called the potential: a store that can only be spent once.

  Useful facts:
  - `sufficient_decrease hLpos hd hL x`
  - `linearize_loss hf hx hu hd : f x - f u ≤ inner ℝ (∇ f x) (x - u)`; `f` is
    convex everywhere, so membership is `Set.mem_univ x : x ∈ Set.univ`
  - `ogd_step x u g η hη : inner ℝ g (x - u)
       = (‖x - u‖^2 - ‖(x - η • g) - u‖^2) / (2 * η) + η / 2 * ‖g‖^2`

  TODO: `e1` and `e2` tidy the constants of `ogd_step` for `η = 1/L`. State the
  three facts, rewrite the last with `e1` and `e2`, and let `linarith` add up.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem potential_step {f : E → ℝ} {L : ℝ} (hLpos : 0 < L)
    (hf : ConvexOn ℝ Set.univ f) (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖) (x u : E) :
    f (x - (1 / L) • ∇ f x) - f u
      ≤ L / 2 * ‖x - u‖^2 - L / 2 * ‖(x - (1 / L) • ∇ f x) - u‖^2 := by
  have e1 : (‖x - u‖^2 - ‖(x - (1 / L) • ∇ f x) - u‖^2) / (2 * (1 / L))
      = L / 2 * ‖x - u‖^2 - L / 2 * ‖(x - (1 / L) • ∇ f x) - u‖^2 := by field_simp
  have e2 : 1 / L / 2 = 1 / (2 * L) := by field_simp
  have h1 := sufficient_decrease hLpos hd hL x
  have h2 := linearize_loss hf (Set.mem_univ x) (Set.mem_univ u) (hd x)
  have h3 := ogd_step x u (∇ f x) (1 / L) (by positivity)
  rw [e1, e2] at h3
  linarith
