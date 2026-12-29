import Mirror.mirror_regret
import Mirror.gd_is_mirror

/- # The first bound, again

  Close the circle. Put `ψ(x) = ‖x‖²/2` into the boss theorem. It is 1-strongly
  convex, its divergence is `‖u - x‖²/2`, and its mirror steps are projected
  gradient steps. What comes out is

      Σ_t ⟪g t, x t - u⟫  ≤  ‖x 0 - u‖²/2η  +  η/2 Σ_t ‖g t‖²

  which is `projected_regret`, the bound you proved with squares and angles. This
  time neither appears.

  It also answers a fair question about the boss: can its hypotheses ever hold?
  Here they do. For a closed convex `K` a run exists by `run_exists`, and each of
  its steps is a mirror step.

  Useful facts:
  - `gd_is_mirror K η g x x' :
       IsMirrorStep (fun z => ‖z‖^2 / 2) K η (innerSL ℝ g) x x'
         ↔ IsNearest K (x - η • g) x'`; for `h : a ↔ b`, `h.2 : b → a`
  - `mirror_linear_regret hm hψ hη h₀ hstep hd hu T`, the first half of the boss
  - `half_sq_strong hK`, strong convexity of `ψ` (proved for you, just below)
  - `one_pos : 0 < 1`

  TODO: turn the projected steps into mirror steps, then apply the boss. The last
  line translates the result back into norms.
-/

open Finset

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem half_sq_strong {K : Set E} (hK : Convex ℝ K) :
    StrongConvexOn K 1 (fun z : E => ‖z‖^2 / 2) := by
  rw [strongConvexOn_iff_convex]
  have h : (fun z : E => ‖z‖^2 / 2 - 1 / 2 * ‖z‖^2) = fun _ => 0 := by funext z; ring
  rw [h]
  exact convexOn_const 0 hK

theorem ogd_from_mirror {K : Set E} (hK : Convex ℝ K) {η : ℝ} (hη : 0 < η)
    {x g : ℕ → E} (h₀ : x 0 ∈ K) (hx : ∀ t, IsNearest K (x t - η • g t) (x (t + 1)))
    {u : E} (hu : u ∈ K) (T : ℕ) :
    ∑ t ∈ range T, inner ℝ (g t) (x t - u)
      ≤ ‖x 0 - u‖^2 / (2 * η) + η / 2 * ∑ t ∈ range T, ‖g t‖^2 := by
  have hd : ∀ y : E, DifferentiableAt ℝ (fun z : E => ‖z‖^2 / 2) y := fun y => by
    simpa only [div_eq_mul_inv] using
      (hasStrictFDerivAt_norm_sq y).hasFDerivAt.differentiableAt.mul_const (2⁻¹ : ℝ)
  have hstep : ∀ t, IsMirrorStep (fun z : E => ‖z‖^2 / 2) K η (innerSL ℝ (g t))
      (x t) (x (t + 1)) := by
    intro t
    exact (gd_is_mirror K η (g t) (x t) (x (t + 1))).2 (hx t)
  have h : ∑ t ∈ range T, innerSL ℝ (g t) (x t - u)
      ≤ bregman (fun z : E => ‖z‖^2 / 2) u (x 0) / η
        + η / (2 * 1) * ∑ t ∈ range T, ‖innerSL ℝ (g t)‖^2 := by
    exact mirror_linear_regret one_pos (half_sq_strong hK) hη h₀ hstep
      (fun t => hd (x t)) hu T
  simpa only [bregman_sq, innerSL_apply_apply, innerSL_apply_norm, mul_one,
    norm_sub_rev u, div_div] using h
