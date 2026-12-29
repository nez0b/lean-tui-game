import Mathlib.Analysis.InnerProductSpace.Basic

/-! Nearest points: the "project back" part of projected gradient descent. -/

/-- `IsNearest K y p`: the point `p` lies in `K`, and no point of `K` is closer to `y`. -/
def IsNearest {E : Type*} [NormedAddCommGroup E] (K : Set E) (y p : E) : Prop :=
  p ∈ K ∧ ∀ w ∈ K, ‖y - p‖ ≤ ‖y - w‖
