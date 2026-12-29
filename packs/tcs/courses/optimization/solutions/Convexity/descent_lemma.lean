import Convexity.line_derivative
import Convexity.gradient_gap
import Mathlib.Analysis.Calculus.Deriv.MeanValue

/- # Boss: the descent lemma

  One gradient step on an L-smooth function makes guaranteed progress:

      f (x - η∇f x)  ≤  f x - η (1 - Lη/2) ‖∇f x‖²

  No convexity is needed, only `‖∇f x - ∇f y‖ ≤ L ‖x - y‖`. The heart of it is a
  parabola that sits above the graph:

      f (x + d)  ≤  f x + ⟪∇f x, d⟫ + (L/2) ‖d‖²

  Books prove this with an integral. Here is a proof without one. Subtract the
  parabola from `f` along the line, and call the difference

      φ(t)  =  f (x + t•d) - t ⟪∇f x, d⟫ - (L/2) t² ‖d‖².

  Its slope is `⟪∇f(x + t•d), d⟫ - ⟪∇f x, d⟫ - L t ‖d‖²`, and your last mission
  says that is `≤ 0` for `t ≥ 0`. So `φ` does not increase on [0, 1], which gives
  `φ 1 ≤ φ 0`. Written out, that is the parabola bound.

  Useful facts:
  - `gradient_gap hL x d ht :
       inner ℝ (∇ f (x + t • d)) d - inner ℝ (∇ f x) d ≤ L * t * ‖d‖^2`
  - `hanti : AntitoneOn φ (Set.Icc 0 1)` turns `0 ≤ 1` into `φ 1 ≤ φ 0`; it first
    wants proofs that `0` and `1` lie in `Set.Icc 0 1`: `Set.left_mem_Icc.2
    zero_le_one` and `Set.right_mem_Icc.2 zero_le_one`
  - `simp [φ] at h` unfolds the definition of `φ` in `h`
  - `inner_neg_right a b : inner ℝ a (-b) = -inner ℝ a b`
  - `inner_smul_right a b r : inner ℝ a (r • b) = r * inner ℝ a b`
  - `norm_neg a : ‖-a‖ = ‖a‖`, `mul_pow`, `Real.norm_eq_abs`, `sq_abs`

  TODO: three gaps. The slope of `φ` is nonpositive; `φ 1 ≤ φ 0` gives the
  parabola; and the step `d = -(η • ∇ f x)` gives the descent lemma.
-/

open Set
open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem smooth_upper_bound {f : E → ℝ} {L : ℝ} (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖) (x d : E) :
    f (x + d) ≤ f x + inner ℝ (∇ f x) d + L / 2 * ‖d‖^2 := by
  let φ : ℝ → ℝ := fun t => f (x + t • d) - t * inner ℝ (∇ f x) d - L / 2 * t^2 * ‖d‖^2
  have hφ : ∀ t, HasDerivAt φ
      (inner ℝ (∇ f (x + t • d)) d - inner ℝ (∇ f x) d - L * t * ‖d‖^2) t := by
    intro t
    have h1 := line_derivative (x := x) (d := d) (t := t) (hd _)
    rw [← inner_gradient_left (hd _)] at h1
    have h2 := (hasDerivAt_id t).mul_const (inner ℝ (∇ f x) d)
    have h3 := (((hasDerivAt_id t).pow 2).const_mul (L / 2)).mul_const (‖d‖^2)
    convert (h1.sub h2).sub h3 using 1
    simp only [id_eq]; push_cast; ring
  have hanti : AntitoneOn φ (Icc 0 1) := by
    apply antitoneOn_of_deriv_nonpos (convex_Icc 0 1)
      (fun t _ => (hφ t).continuousAt.continuousWithinAt)
      (fun t _ => (hφ t).differentiableAt.differentiableWithinAt)
    intro t ht
    rw [interior_Icc] at ht
    rw [(hφ t).deriv]
    -- `ht.1 : 0 < t`
    linarith [gradient_gap hL x d ht.1.le]
  have h := hanti (left_mem_Icc.2 zero_le_one) (right_mem_Icc.2 zero_le_one) zero_le_one
  simp [φ] at h
  linarith

theorem descent_lemma {f : E → ℝ} {L : ℝ} (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖) (x : E) (η : ℝ) :
    f (x - η • ∇ f x) ≤ f x - η * (1 - L * η / 2) * ‖∇ f x‖^2 := by
  have h := smooth_upper_bound hd hL x (-(η • ∇ f x))
  rw [← sub_eq_add_neg, inner_neg_right, inner_smul_right, real_inner_self_eq_norm_sq,
    norm_neg, norm_smul, mul_pow, Real.norm_eq_abs, sq_abs] at h
  linarith
