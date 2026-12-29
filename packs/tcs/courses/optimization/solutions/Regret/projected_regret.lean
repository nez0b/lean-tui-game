import Convexity.telescope
import Regret.ogd_step
import Regret.nearest_closer

/- # Regret with a boundary

  Projected online gradient descent: take the gradient step, then go to a
  nearest point of `K`. In Lean,

      hx : ∀ t, IsNearest K (x t - η • g t) (x (t + 1))

  The identity `ogd_step` measures the distance from `u` to the point *before*
  projecting. By `nearest_closer`, projecting only shortens that distance, so the
  identity becomes an inequality that points the right way:

      ⟪g t, x t - u⟫
        ≤  ‖x t - u‖²/2η - ‖x (t+1) - u‖²/2η  +  η/2 ‖g t‖²

  The first two terms telescope, and the bound is the same as without `K`.

  Useful facts:
  - `ogd_step x u g η hη : inner ℝ g (x - u)
       = (‖x - u‖^2 - ‖(x - η • g) - u‖^2) / (2 * η) + η / 2 * ‖g‖^2`
  - `nearest_closer hK hp hu : ‖p - u‖ ≤ ‖y - u‖`
  - `sub_div a b c : (a - b) / c = a / c - b / c`
  - `gcongr` proves an inequality between two expressions of the same shape by
    asking only for the parts that differ

  TODO: prove the one-round bound `step`. The sum is done for you; finish by
  dropping the final distance.
-/

open Finset

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem projected_regret {K : Set E} (hK : Convex ℝ K) {η : ℝ} (hη : 0 < η)
    {x g : ℕ → E} (hx : ∀ t, IsNearest K (x t - η • g t) (x (t + 1)))
    {u : E} (hu : u ∈ K) (T : ℕ) :
    ∑ t ∈ range T, inner ℝ (g t) (x t - u)
      ≤ ‖x 0 - u‖^2 / (2 * η) + η / 2 * ∑ t ∈ range T, ‖g t‖^2 := by
  have step : ∀ t, inner ℝ (g t) (x t - u)
      ≤ (‖x t - u‖^2 / (2 * η) - ‖x (t + 1) - u‖^2 / (2 * η)) + η / 2 * ‖g t‖^2 := by
    intro t
    rw [ogd_step (x t) u (g t) η hη, sub_div]
    gcongr
    exact nearest_closer hK (hx t) hu
  have h := sum_le_sum fun t (_ : t ∈ range T) => step t
  rw [sum_add_distrib, telescope (fun t => ‖x t - u‖^2 / (2 * η)), ← mul_sum] at h
  have hT : 0 ≤ ‖x T - u‖^2 / (2 * η) := by positivity
  linarith
