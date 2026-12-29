import Voyage.Prelude
import Voyage.Optimization.Nearest
import Mathlib.Analysis.InnerProductSpace.Projection.Minimal

/- # Projecting never hurts

  Let `p` be the point of `K` nearest to `y`, and `u` any point of `K`. Seen from
  `p`, the directions to `y` and to `u` make an angle of at least 90 degrees:

            y ●                       ⟪y - p, u - p⟫ ≤ 0
               ╲
          ______╲ p_________          If the angle were sharp, a small step
         |       ●          |         from p towards u would stay in K and
         |   K       ● u    |         come closer to y.
         |__________________|

  Now expand the square from `y` to `u` through `p`:

      ‖y - u‖²  =  ‖y - p‖² - 2⟪y - p, u - p⟫ + ‖p - u‖²  ≥  ‖p - u‖²

  So replacing `y` by `p` brings you closer to every point of `K` at once. A
  regret proof can use this without knowing which rival `u` matters.

  Useful facts:
  - `norm_eq_iInf_iff_real_inner_le_zero hK hp :
       ‖y - p‖ = ⨅ w : K, ‖y - w‖ ↔ ∀ w ∈ K, inner ℝ (y - p) (w - p) ≤ 0`
    for `hK : Convex ℝ K` and `hp : p ∈ K`; `.1` is the left-to-right direction
  - `sq_nonneg a : 0 ≤ a^2`
  - `le_of_sq_le_sq : a^2 ≤ b^2 → 0 ≤ b → a ≤ b`

  TODO: `heq` restates "nearest" with an infimum. Get the angle from it, then the
  distances from the angle.
-/

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem nearest_angle {K : Set E} (hK : Convex ℝ K) {y p w : E}
    (hp : IsNearest K y p) (hw : w ∈ K) :
    inner ℝ (y - p) (w - p) ≤ 0 := by
  have : Nonempty K := ⟨⟨w, hw⟩⟩
  have hbdd : BddBelow (Set.range fun w : K => ‖y - w‖) :=
    ⟨0, by rintro _ ⟨w, rfl⟩; exact norm_nonneg _⟩
  have heq : ‖y - p‖ = ⨅ w : K, ‖y - w‖ :=
    le_antisymm (le_ciInf fun w => hp.2 w w.2) (ciInf_le hbdd (⟨p, hp.1⟩ : K))
  exact (norm_eq_iInf_iff_real_inner_le_zero hK hp.1).1 heq w hw

theorem nearest_closer {K : Set E} (hK : Convex ℝ K) {y p u : E}
    (hp : IsNearest K y p) (hu : u ∈ K) :
    ‖p - u‖ ≤ ‖y - u‖ := by
  have e : ‖y - u‖^2 = ‖y - p‖^2 - 2 * inner ℝ (y - p) (u - p) + ‖p - u‖^2 := by
    rw [← sub_sub_sub_cancel_right y u p, norm_sub_sq_real, norm_sub_rev p u]
  have h2 : ‖p - u‖^2 ≤ ‖y - u‖^2 := by
    have h := nearest_angle hK hp hu
    linarith [sq_nonneg ‖y - p‖]
  exact le_of_sq_le_sq h2 (norm_nonneg _)
