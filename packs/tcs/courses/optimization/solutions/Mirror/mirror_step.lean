import Mirror.three_point
import Mirror.bregman_strong
import Mirror.mirror_optimality

/- # One mirror step

  The mirror version of `ogd_step`:

      η g(x - u)  ≤  D(u, x) - D(u, x')  +  (η²/2m) ‖g‖²

  Split the cost at the new point: `x - u = (x - x') + (x' - u)`.

      η g(x' - u)  ≤  D(u, x) - D(u, x') - D(x', x)   (optimality, three points)
      η g(x - x')  ≤  η ‖g‖ ‖x' - x‖                  (dual norm)
                   ≤  (η²/2m)‖g‖² + (m/2)‖x' - x‖²    (2ab ≤ a² + b²)
      (m/2)‖x' - x‖²  ≤  D(x', x)                     (strong convexity)

  Add all of it. The two copies of `D(x', x)` cancel: the bonus for having moved
  pays exactly for the gradient being measured at the old point.

  Useful facts:
  - `mirror_optimality hK h hd' hu :
       0 ≤ η * g (u - x') + (fderiv ℝ ψ x' - fderiv ℝ ψ x) (u - x')`
  - `three_point ψ u x x'`, to rewrite the last term of that
  - `bregman_strong hψ hx hy hd : m / 2 * ‖y - x‖^2 ≤ bregman ψ y x`
  - `mul_le_mul_of_nonneg_left : a ≤ b → 0 ≤ c → c * a ≤ c * b`
  - `hψ.1 : Convex ℝ K` and `h.1 : x' ∈ K`

  TODO: `h3`, `h4` and `young` are done: dual norm, splitting, and the square.
  Collect the other three facts and add up.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem mirror_step {ψ : E → ℝ} {K : Set E} {m : ℝ} (hm : 0 < m)
    (hψ : StrongConvexOn K m ψ) {η : ℝ} (hη : 0 < η) {g : E →L[ℝ] ℝ} {x x' u : E}
    (hx : x ∈ K) (hu : u ∈ K) (h : IsMirrorStep ψ K η g x x')
    (hd : DifferentiableAt ℝ ψ x) (hd' : DifferentiableAt ℝ ψ x') :
    η * g (x - u)
      ≤ bregman ψ u x - bregman ψ u x' + η^2 / (2 * m) * ‖g‖^2 := by
  have h3 : g (x - x') ≤ ‖g‖ * ‖x' - x‖ := by
    rw [norm_sub_rev]
    exact (le_abs_self _).trans (g.le_opNorm _)
  have h4 : g (x - u) = g (x - x') - g (u - x') := by
    simp only [map_sub]
    ring
  have young : η * (‖g‖ * ‖x' - x‖) ≤ η^2 / (2 * m) * ‖g‖^2 + m / 2 * ‖x' - x‖^2 := by
    have hsq : 0 ≤ (η * ‖g‖ - m * ‖x' - x‖)^2 / (2 * m) := by positivity
    have e : (η * ‖g‖ - m * ‖x' - x‖)^2 / (2 * m)
        = η^2 / (2 * m) * ‖g‖^2 + m / 2 * ‖x' - x‖^2 - η * (‖g‖ * ‖x' - x‖) := by
      field_simp
      ring
    linarith
  have h1 := mirror_optimality hψ.1 h hd' hu
  rw [three_point] at h1
  have h2 := bregman_strong hψ hx h.1 hd
  have h5 := mul_le_mul_of_nonneg_left h3 hη.le
  rw [h4]
  linarith
