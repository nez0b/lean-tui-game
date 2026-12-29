import Voyage.Optimization.Game

/- # Best responses exist

  Fix the row player's mix `p`. What should the column player answer? The payoff
  `q ↦ pᵀ A q` is continuous, and the simplex is compact, so some `q` attains the
  maximum. (For a linear function a single column is enough. We only need that a
  best answer exists.)

  Compactness is worth a word. A set in ℝⁿ is compact when it is closed and
  bounded, and Mathlib has it for the simplex. The extreme value theorem then
  reads:

  - `IsCompact.exists_isMaxOn : IsCompact s → s.Nonempty → ContinuousOn f s →
       ∃ x ∈ s, IsMaxOn f s x`

  `IsMaxOn f s x` unfolds to `∀ y ∈ s, f y ≤ f x`, which is what we want.

  Useful facts:
  - `isCompact_stdSimplex κ : IsCompact (stdSimplex ℝ κ)`
  - `hc.continuousOn : ContinuousOn f s`, for `hc : Continuous f`
  - `fun_prop` proves continuity of functions built from continuous pieces

  The simplex must not be empty, so the game needs at least one column. That is
  `[Nonempty κ]`. `Pi.single j 1` is the strategy that always plays `j`.

  TODO: apply the extreme value theorem.
-/

open Matrix

theorem best_response {ι κ : Type*} [Fintype ι] [Fintype κ] [Nonempty κ]
    (A : Matrix ι κ ℝ) (p : ι → ℝ) :
    ∃ q ∈ stdSimplex ℝ κ, ∀ q' ∈ stdSimplex ℝ κ, p ⬝ᵥ A *ᵥ q' ≤ p ⬝ᵥ A *ᵥ q := by
  classical
  have hne : (stdSimplex ℝ κ).Nonempty :=
    ⟨_, single_mem_stdSimplex ℝ (Classical.arbitrary κ)⟩
  have hc : Continuous fun q : κ → ℝ => p ⬝ᵥ A *ᵥ q := by fun_prop
  exact (isCompact_stdSimplex κ).exists_isMaxOn hne hc.continuousOn
