import Voyage.Prelude
import Voyage.Optimization.Nearest
import Mathlib.Analysis.InnerProductSpace.Projection.Minimal

/- # A nearest point exists

  Real decisions live in a set `K`: a ball, a simplex, a polytope. If a gradient
  step leaves `K`, walk back to the nearest point of `K`. This course writes

      IsNearest K y p   :=   p ∈ K  ∧  ∀ w ∈ K, ‖y - p‖ ≤ ‖y - w‖

  for "p is a point of K nearest to y". Before using such a point, make sure
  there is one. For a closed, convex, nonempty `K` in a complete space there is.
  Mathlib proves it with a minimizing sequence and the parallelogram law:

  - `exists_norm_eq_iInf_of_complete_convex hne hcomplete hK y :
       ∃ v ∈ K, ‖y - v‖ = ⨅ w : K, ‖y - w‖`

  `⨅ w : K, ‖y - w‖` is the infimum of the distances. Your job is to turn "equal
  to the infimum" into "at most every distance".

  Useful facts:
  - `hcl.isComplete : IsComplete K`, for a closed set `hcl : IsClosed K` in a
    complete space
  - `ciInf_le : BddBelow (Set.range f) → ∀ w, ⨅ i, f i ≤ f w`. Over the real
    numbers an infimum needs a lower bound to make sense; `hbdd` is that proof.
  - `(⟨w, hw⟩ : K)` packs a point and the proof that it lies in `K`

  TODO: `obtain` the point, then use it.
-/

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem nearest_exists {K : Set E} (hne : K.Nonempty) (hcl : IsClosed K)
    (hK : Convex ℝ K) (y : E) : ∃ p, IsNearest K y p := by
  have hbdd : BddBelow (Set.range fun w : K => ‖y - w‖) :=
    ⟨0, by rintro _ ⟨w, rfl⟩; exact norm_nonneg _⟩
  obtain ⟨p, hp, h⟩ := exists_norm_eq_iInf_of_complete_convex hne hcl.isComplete hK y
  refine ⟨p, hp, fun w hw => ?_⟩
  rw [h]
  exact ciInf_le hbdd (⟨w, hw⟩ : K)
