import Voyage.Prelude
import Voyage.Optimization.Mirror
import Mathlib.Analysis.Calculus.LocalExtr.Basic

/- # What a minimizer knows

  Gradient descent subtracts a gradient from a point. Without an inner product
  that makes no sense: a gradient is not a point. Mirror descent asks a question
  instead. Which point of `K` is best for the current loss, if moving away from
  `x` costs `D(·, x)`?

      x'  minimises   w  ↦  η g(w) + D(w, x)    over K

  In Lean this is `IsMirrorStep ψ K η g x x'`, a pair: `x' ∈ K`, and the
  minimality. We never need a formula for `x'`, only what minimality implies. The
  derivative at `x'` in the direction of any `u ∈ K` cannot be negative:

      0  ≤  η g(u - x') + (ψ'(x') - ψ'(x))(u - x')

  Otherwise a small step from `x'` towards `u`, which stays in the convex set
  `K`, would do better.

  Useful facts:
  - `hderiv`, the derivative of the objective at `x'` (computed for you)
  - `IsMinOn.localize : IsMinOn f K x' → IsLocalMinOn f K x'`, where
    `IsMinOn f K x'` unfolds to `∀ w ∈ K, f x' ≤ f w`
  - `IsLocalMinOn.hasFDerivWithinAt_nonneg : IsLocalMinOn f K a →
       HasFDerivWithinAt f f' K a → y ∈ posTangentConeAt K a → 0 ≤ f' y`
  - `sub_mem_posTangentConeAt_of_segment_subset : segment ℝ x' u ⊆ K →
       u - x' ∈ posTangentConeAt K x'`, "the direction to u points into K"
  - `hK.segment_subset hx' hu : segment ℝ x' u ⊆ K`

  TODO: make the minimum local, then apply the first-order condition.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem mirror_optimality {ψ : E → ℝ} {K : Set E} (hK : Convex ℝ K) {η : ℝ}
    {g : E →L[ℝ] ℝ} {x x' : E} (h : IsMirrorStep ψ K η g x x')
    (hd : DifferentiableAt ℝ ψ x') {u : E} (hu : u ∈ K) :
    0 ≤ η * g (u - x') + (fderiv ℝ ψ x' - fderiv ℝ ψ x) (u - x') := by
  obtain ⟨hx', hmin⟩ := h
  have hderiv : HasFDerivAt (fun w => η * g w + bregman ψ w x)
      (η • g + (fderiv ℝ ψ x' - fderiv ℝ ψ x)) x' := by
    have h1 := (g.hasFDerivAt (x := x')).const_mul η
    have h2 := (hd.hasFDerivAt.sub_const (ψ x)).sub
      ((fderiv ℝ ψ x).hasFDerivAt.comp x' ((hasFDerivAt_id x').sub_const x))
    exact h1.add h2
  have hloc : IsLocalMinOn (fun w => η * g w + bregman ψ w x) K x' :=
    IsMinOn.localize fun w hw => hmin w hw
  exact hloc.hasFDerivWithinAt_nonneg hderiv.hasFDerivWithinAt
    (sub_mem_posTangentConeAt_of_segment_subset (hK.segment_subset hx' hu))
