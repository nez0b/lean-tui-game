import Mathlib.Analysis.Calculus.FDeriv.Basic
import Mathlib.Analysis.Normed.Module.Basic

/-! Mirror descent in a real normed space. A gradient is a continuous linear map
`g : E →L[ℝ] ℝ`, and its norm `‖g‖` is the dual norm. -/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

/-- The Bregman divergence: how far `ψ y` lies above the tangent to `ψ` at `x`. -/
noncomputable def bregman (ψ : E → ℝ) (y x : E) : ℝ :=
  ψ y - ψ x - fderiv ℝ ψ x (y - x)

/-- `x'` is a mirror step from `x`: among all points `w` of `K`, it minimises
`η * g w + bregman ψ w x`. -/
def IsMirrorStep (ψ : E → ℝ) (K : Set E) (η : ℝ) (g : E →L[ℝ] ℝ) (x x' : E) : Prop :=
  x' ∈ K ∧ ∀ w ∈ K, η * g x' + bregman ψ x' x ≤ η * g w + bregman ψ w x
