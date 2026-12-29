import Regret.ogd_step

/- # Regret without a boundary

  Online learning is a game of rounds. In round `t` you play a point `x t`, then
  an opponent reveals a vector `g t`, and you pay `⟪g t, x t⟫`. Your regret
  against a fixed rival `u` is what you paid minus what `u` would have paid:

      Σ_t ⟪g t, x t - u⟫

  Online gradient descent plays `x (t+1) = x t - η • g t`. Sum the identity from
  "One step of descent" over the rounds. The distances telescope:

      Σ_t ⟪g t, x t - u⟫
        =  (‖x 0 - u‖² - ‖x T - u‖²) / 2η  +  η/2 Σ_t ‖g t‖²

  Throw away `-‖x T - u‖²`, which only helps, and you have the regret bound. The
  opponent may choose `g t` after seeing `x t`: nothing here forbids it.

  Useful facts:
  - `ogd_step x u g η hη : inner ℝ g (x - u)
       = (‖x - u‖^2 - ‖(x - η • g) - u‖^2) / (2 * η) + η / 2 * ‖g‖^2`
  - `sum_range_succ f n :
       ∑ t ∈ range (n + 1), f t = ∑ t ∈ range n, f t + f n`
  - `sub_div a b c : (a - b) / c = a / c - b / c`
  - `positivity` proves that squares, and quotients by positive numbers, are `≥ 0`

  TODO: finish the induction for the exact identity. Then drop the last distance.
-/

open Finset

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem ogd_sum {x g : ℕ → E} {η : ℝ} (hη : 0 < η)
    (hx : ∀ t, x (t + 1) = x t - η • g t) (u : E) (T : ℕ) :
    ∑ t ∈ range T, inner ℝ (g t) (x t - u)
      = (‖x 0 - u‖^2 - ‖x T - u‖^2) / (2 * η) + η / 2 * ∑ t ∈ range T, ‖g t‖^2 := by
  induction T with
  | zero => simp
  | succ n ih =>
    rw [sum_range_succ, sum_range_succ, ih, ogd_step (x n) u (g n) η hη, ← hx n]
    ring

theorem ogd_regret {x g : ℕ → E} {η : ℝ} (hη : 0 < η)
    (hx : ∀ t, x (t + 1) = x t - η • g t) (u : E) (T : ℕ) :
    ∑ t ∈ range T, inner ℝ (g t) (x t - u)
      ≤ ‖x 0 - u‖^2 / (2 * η) + η / 2 * ∑ t ∈ range T, ‖g t‖^2 := by
  have h : 0 ≤ ‖x T - u‖^2 / (2 * η) := by positivity
  rw [ogd_sum hη hx u T, sub_div]
  linarith
