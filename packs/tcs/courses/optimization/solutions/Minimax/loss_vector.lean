import Voyage.Optimization.Game

/- # The payoff as a loss

  Look at the game through the row player's eyes. If column plays `q`, then row
  pays `⟪A q, p⟫`: a linear loss in `p` whose gradient is the vector `A q`. So the
  row player can treat the game as online learning, with `g = A q`.

  To run gradient descent we also need a bound `G` on the gradients `A q`. The map
  `q ↦ A q` is continuous and the simplex is compact, so one bound serves all `q`.
  We ask for `G > 0`, because the step size `D / (G √T)` divides by it.

  Useful facts:
  - `EuclideanSpace.inner_eq_star_dotProduct x y :
       inner ℝ x y = y.ofLp ⬝ᵥ star x.ofLp`. Over ℝ, `star` does nothing, and
    `simp` removes it.
  - `IsCompact.exists_bound_of_continuousOn : IsCompact s → ContinuousOn f s →
       ∃ C, ∀ x ∈ s, ‖f x‖ ≤ C`
  - `le_max_left a b : a ≤ max a b`; and `positivity` proves `0 < max C 1`

  TODO: prove the identity, then the bound with `G := max C 1`.
-/

open Matrix

variable {ι κ : Type*} [Fintype ι] [Fintype κ]

theorem payoff_inner (A : Matrix ι κ ℝ) (x : EuclideanSpace ℝ ι) (q : κ → ℝ) :
    x.ofLp ⬝ᵥ A *ᵥ q = inner ℝ (WithLp.toLp 2 (A *ᵥ q)) x := by
  simp [EuclideanSpace.inner_eq_star_dotProduct]

theorem loss_bound (A : Matrix ι κ ℝ) :
    ∃ G > 0, ∀ q ∈ stdSimplex ℝ κ, ‖WithLp.toLp 2 (A *ᵥ q)‖ ≤ G := by
  have hc : Continuous fun q : κ → ℝ => WithLp.toLp 2 (A *ᵥ q) := by fun_prop
  obtain ⟨C, hC⟩ := (isCompact_stdSimplex κ).exists_bound_of_continuousOn hc.continuousOn
  exact ⟨max C 1, by positivity, fun q hq => (hC q hq).trans (le_max_left _ _)⟩
