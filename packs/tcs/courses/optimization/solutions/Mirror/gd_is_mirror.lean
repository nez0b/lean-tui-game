import Voyage.Prelude
import Voyage.Optimization.Mirror
import Voyage.Optimization.Nearest
import Mathlib.Analysis.InnerProductSpace.Calculus

/- # Back where you started

  Take the mirror map `ψ(x) = ‖x‖²/2` on an inner product space. Its divergence is
  half the squared distance, and completing the square gives

      η⟪g, w⟫ + ‖w - x‖²/2  =  ‖(x - η•g) - w‖²/2  +  (terms without w)

  So minimising the left side over `K` is the same as finding the nearest point of
  `K` to `x - η•g`. A mirror step with this `ψ` *is* a projected gradient step:

      IsMirrorStep (‖·‖²/2) K η g x x'   ↔   IsNearest K (x - η•g) x'

  Projected gradient descent was a special case of mirror descent all along. In
  the next and last mission you feed this back into the boss.

  Here `innerSL ℝ g` is the vector `g` seen as a linear map, `w ↦ ⟪g, w⟫`.

  Useful facts:
  - `add_le_add_iff_right c : a + c ≤ b + c ↔ a ≤ b`
  - `and_congr_right : (a → (b ↔ c)) → (a ∧ b ↔ a ∧ c)`
  - `forall₂_congr`, the same idea under two `∀`
  - `div_le_div_iff_of_pos_right : 0 < c → (a / c ≤ b / c ↔ a ≤ b)`
  - `sq_le_sq₀ : 0 ≤ a → 0 ≤ b → (a^2 ≤ b^2 ↔ a ≤ b)`

  TODO: the divergence and the completed square are done. Prove the equivalence:
  rewrite with `key`, then remove the constant, the half and the squares.
-/

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem bregman_sq (x y : E) :
    bregman (fun z : E => ‖z‖^2 / 2) y x = ‖y - x‖^2 / 2 := by
  have h : HasFDerivAt (fun z : E => ‖z‖^2 / 2) (innerSL ℝ x) x := by
    have h := ((hasStrictFDerivAt_norm_sq x).hasFDerivAt).mul_const (1 / 2)
    convert h using 1
    · ext z; ring
    · ext z; simp
  simp only [bregman, h.fderiv, innerSL_apply_apply, inner_sub_right, real_inner_self_eq_norm_sq]
  rw [norm_sub_sq_real, real_inner_comm]
  ring

theorem gd_is_mirror (K : Set E) (η : ℝ) (g x x' : E) :
    IsMirrorStep (fun z : E => ‖z‖^2 / 2) K η (innerSL ℝ g) x x'
      ↔ IsNearest K (x - η • g) x' := by
  have key : ∀ w, η * innerSL ℝ g w + bregman (fun z : E => ‖z‖^2 / 2) w x
      = ‖(x - η • g) - w‖^2 / 2 + (η * inner ℝ g x - η^2 * ‖g‖^2 / 2) := by
    intro w
    have e : (x - η • g) - w = (x - w) - η • g := by abel
    rw [bregman_sq, innerSL_apply_apply, e, norm_sub_sq_real (x - w), inner_smul_right,
      norm_smul, mul_pow, Real.norm_eq_abs, sq_abs, norm_sub_rev w x, inner_sub_left,
      real_inner_comm g x, real_inner_comm g w]
    ring
  unfold IsMirrorStep IsNearest
  simp only [key, add_le_add_iff_right]
  refine and_congr_right fun _ => forall₂_congr fun w _ => ?_
  rw [div_le_div_iff_of_pos_right two_pos, sq_le_sq₀ (norm_nonneg _) (norm_nonneg _)]
