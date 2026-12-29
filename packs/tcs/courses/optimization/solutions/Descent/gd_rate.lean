import Convexity.telescope
import Descent.values_decrease
import Descent.potential_step

/- # Boss: the 1/T rate

  Gradient descent with step `1/L` on a convex, L-smooth function satisfies

      f(x T) - f(u)  ≤  L ‖x 0 - u‖² / (2T)

  for every `u`, in particular for a minimizer. No diameter, no bound on the
  gradients, and the last point is good, not only the average. That is what
  smoothness buys over the 1/√T of online learning.

  The proof adds up `T` rounds of the potential:

      T (f(x T) - f(u))
        ≤  Σ_{t<T} ( f(x (t+1)) - f(u) )                (values decrease)
        ≤  Σ_{t<T} ( (L/2)‖x t - u‖² - (L/2)‖x (t+1) - u‖² )    (potential)
        =  (L/2)‖x 0 - u‖² - (L/2)‖x T - u‖²            (telescope)

  Useful facts:
  - `potential_step hLpos hf hd hL x u`
  - `values_decrease hLpos hd hL hx`, which applied to a proof of `t + 1 ≤ T`
    gives `f (x T) ≤ f (x (t + 1))`; `mem_range.1 ht : t < T` is such a proof,
    because `t < T` means `t + 1 ≤ T` in Lean
  - `le_div_iff₀ : 0 < c → (a ≤ b / c ↔ a * c ≤ b)`

  TODO: prove the bound `h` term by term. The telescoping is done for you.
  Finish by dropping the last distance and dividing by `T`.
-/

open Finset
open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem gd_rate {f : E → ℝ} {L : ℝ} (hLpos : 0 < L)
    (hf : ConvexOn ℝ Set.univ f) (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖)
    {x : ℕ → E} (hx : ∀ t, x (t + 1) = x t - (1 / L) • ∇ f (x t))
    (u : E) {T : ℕ} (hT : 0 < T) :
    f (x T) - f u ≤ L * ‖x 0 - u‖^2 / (2 * T) := by
  have hT' : (0 : ℝ) < T := by exact_mod_cast hT
  have h : ∑ t ∈ range T, (f (x T) - f u)
      ≤ ∑ t ∈ range T, (L / 2 * ‖x t - u‖^2 - L / 2 * ‖x (t + 1) - u‖^2) := by
    apply sum_le_sum
    intro t ht
    have h1 := potential_step hLpos hf hd hL (x t) u
    rw [← hx t] at h1
    have h2 := values_decrease hLpos hd hL hx (mem_range.1 ht)
    simp only at h2
    linarith
  rw [telescope (fun t => L / 2 * ‖x t - u‖^2), sum_const, card_range, nsmul_eq_mul] at h
  -- h : T * (f (x T) - f u) ≤ L / 2 * ‖x 0 - u‖^2 - L / 2 * ‖x T - u‖^2
  have h3 : 0 ≤ L / 2 * ‖x T - u‖^2 := by positivity
  rw [le_div_iff₀ (by positivity)]
  linarith
