import Convexity.telescope
import Convexity.first_order
import Mirror.bregman_nonneg
import Mirror.mirror_step

/- # Boss: mirror descent

  Let `ψ` be m-strongly convex on `K` in whatever norm the space has, and let
  every `x (t+1)` be a mirror step from `x t` for the gradient `g t`. Then

      Σ_t g_t(x t - u)  ≤  D(u, x 0)/η  +  (η/2m) Σ_t ‖g t‖²        (dual norm)

  and for convex losses `f t`, with `g t` the derivative of `f t` at `x t`, the
  same bound holds for `Σ_t ( f_t(x t) - f_t(u) )`.

  Why bother with other norms? On the simplex in dimension n, gradients with
  entries in [-1, 1] have Euclidean norm up to √n, but dual norm 1 for the ℓ₁
  geometry. The right mirror map replaces √n by √(log n).

  Three honest notes on the assumptions. The steps are assumed to be minimizers
  (`hstep`); this theorem does not show that minimizers exist, which depends on
  `ψ` and `K`. `ψ` must be differentiable at the points the run visits (`hd`), but
  not elsewhere, so entropy on the simplex is allowed. And there is no
  boundedness assumption at all.

  Useful facts:
  - `mirror_step hm hψ hη hx hu h hd hd' : η * g (x - u)
       ≤ bregman ψ u x - bregman ψ u x' + η^2 / (2 * m) * ‖g‖^2`
  - `bregman_nonneg hψ hx hy hd : 0 ≤ bregman ψ y x`, for a convex `ψ`; a strongly
    convex one is convex: `hψ.convexOn fun r => by positivity`
  - `first_order_fderiv hf hx hy hd : f x + fderiv ℝ f x (y - x) ≤ f y`
  - `neg_sub a b : -(a - b) = b - a` and `map_neg f a : f (-a) = -f a`

  TODO: in the first theorem prove `hs` and `hT` and finish. Then derive the
  statement for losses, round by round.
-/

open Finset

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem mirror_linear_regret {ψ : E → ℝ} {K : Set E} {m : ℝ} (hm : 0 < m)
    (hψ : StrongConvexOn K m ψ) {η : ℝ} (hη : 0 < η) {x : ℕ → E} {g : ℕ → E →L[ℝ] ℝ}
    (h₀ : x 0 ∈ K) (hstep : ∀ t, IsMirrorStep ψ K η (g t) (x t) (x (t + 1)))
    (hd : ∀ t, DifferentiableAt ℝ ψ (x t)) {u : E} (hu : u ∈ K) (T : ℕ) :
    ∑ t ∈ range T, g t (x t - u)
      ≤ bregman ψ u (x 0) / η + η / (2 * m) * ∑ t ∈ range T, ‖g t‖^2 := by
  have hmem : ∀ t, x t ∈ K := fun t => by
    cases t with
    | zero => exact h₀
    | succ n => exact (hstep n).1
  have hs : ∑ t ∈ range T, η * g t (x t - u)
      ≤ ∑ t ∈ range T, (bregman ψ u (x t) - bregman ψ u (x (t + 1))
          + η^2 / (2 * m) * ‖g t‖^2) := by
    exact sum_le_sum fun t _ =>
      mirror_step hm hψ hη (hmem t) hu (hstep t) (hd t) (hd (t + 1))
  rw [sum_add_distrib, telescope (fun t => bregman ψ u (x t)), ← mul_sum, ← mul_sum] at hs
  have hT : 0 ≤ bregman ψ u (x T) := by
    exact bregman_nonneg (hψ.convexOn fun r => by positivity) (hmem T) hu (hd T)
  have e : η * (bregman ψ u (x 0) / η + η / (2 * m) * ∑ t ∈ range T, ‖g t‖^2)
      = bregman ψ u (x 0) + η^2 / (2 * m) * ∑ t ∈ range T, ‖g t‖^2 := by field_simp
  apply le_of_mul_le_mul_left _ hη
  rw [e]
  linarith

theorem mirror_regret {ψ : E → ℝ} {K : Set E} {m : ℝ} (hm : 0 < m)
    (hψ : StrongConvexOn K m ψ) {η : ℝ} (hη : 0 < η) {f : ℕ → E → ℝ}
    (hf : ∀ t, ConvexOn ℝ K (f t)) {x : ℕ → E} (h₀ : x 0 ∈ K)
    (hstep : ∀ t, IsMirrorStep ψ K η (fderiv ℝ (f t) (x t)) (x t) (x (t + 1)))
    (hfd : ∀ t, DifferentiableAt ℝ (f t) (x t))
    (hd : ∀ t, DifferentiableAt ℝ ψ (x t)) {u : E} (hu : u ∈ K) (T : ℕ) :
    ∑ t ∈ range T, (f t (x t) - f t u)
      ≤ bregman ψ u (x 0) / η
        + η / (2 * m) * ∑ t ∈ range T, ‖fderiv ℝ (f t) (x t)‖^2 := by
  have hmem : ∀ t, x t ∈ K := fun t => by
    cases t with
    | zero => exact h₀
    | succ n => exact (hstep n).1
  refine le_trans (sum_le_sum fun t _ => ?_)
    (mirror_linear_regret hm hψ hη h₀ hstep hd hu T)
  have h := first_order_fderiv (hf t) (hmem t) hu (hfd t)
  rw [← neg_sub (x t) u, map_neg] at h
  linarith
