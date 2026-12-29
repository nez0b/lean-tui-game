import Voyage.Optimization.Mirror
import Convexity.strong_lower_bound

/- # A ruler with a guarantee

  A mirror map must not be flat, or its divergence would call distant points
  close. The condition is strong convexity *in the norm you work with*:

      D(y, x)  ≥  (m/2) ‖y - x‖²

  `StrongConvexOn K m ψ` is stated for any norm, and so was your proof of
  `strong_lower_fderiv`. That is why the first form of that mission avoided
  gradients and inner products: today it pays off.

  Two mirror maps to keep in mind:

      ψ(x) = ‖x‖²/2           m = 1 in the Euclidean norm       D = ‖y - x‖²/2
      ψ(p) = Σ p_i log p_i    m = 1 in the ℓ₁ norm (Pinsker)    D = KL(q ‖ p)
             (on the simplex)

  The first is where this planet ends. The second leads to Hedge, and is not
  proved in this course.

  Useful fact:
  - `strong_lower_fderiv hf hx hy hd :
       f x + fderiv ℝ f x (y - x) + m / 2 * ‖y - x‖^2 ≤ f y`

  TODO: unfold the divergence and rearrange.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem bregman_strong {ψ : E → ℝ} {K : Set E} {m : ℝ} (hψ : StrongConvexOn K m ψ)
    {x y : E} (hx : x ∈ K) (hy : y ∈ K) (hd : DifferentiableAt ℝ ψ x) :
    m / 2 * ‖y - x‖^2 ≤ bregman ψ y x := by
  have h := strong_lower_fderiv hψ hx hy hd
  unfold bregman
  linarith
