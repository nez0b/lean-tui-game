import Regret.run_exists
import Regret.tuned_regret
import Minimax.simplex_ready
import Minimax.best_response
import Minimax.loss_vector

/- # Learning to play

  Now let the two players meet for `T` rounds.

      row      runs projected online gradient descent on the simplex:
               p (t+1) = nearest point of the simplex to  p t - η A q_t
      column   sees p t and plays a best response q t

  Column has every advantage. Still, the regret bound does not care who picks the
  losses, so after `T` rounds, against every fixed mix `u`,

      Σ_t ( p_tᵀ A q_t - uᵀ A q_t )  ≤  2 G √T.

  In the proof, `choose best hmem hbest using best_response A` turns "a best
  response exists" into a function `best`. The gradient oracle for the run is
  then `y ↦ A (best y)`, which depends on the current point: that is why
  `run_exists` accepts a function of the point.

  Useful facts:
  - `tuned_regret hK hD hG hdiam hg h₀ T hx hu :
       ∑ t ∈ range T, inner ℝ (g t) (x t - u) ≤ D * G * √T`
  - `simplexE_convex`, `simplexE_diam hx hy : ‖x - y‖ ≤ 2`
  - `hbound q hq : ‖WithLp.toLp 2 (A *ᵥ q)‖ ≤ G`
  - `hmem p : best p ∈ stdSimplex ℝ κ`
  - `two_pos : 0 < 2`

  TODO: everything is assembled except the regret bound itself, `h`.
-/

open Finset Matrix

theorem no_regret_play {ι κ : Type*} [Fintype ι] [Fintype κ] [Nonempty ι] [Nonempty κ]
    (A : Matrix ι κ ℝ) :
    ∃ C > 0, ∀ T : ℕ, ∃ (p : ℕ → ι → ℝ) (q : ℕ → κ → ℝ),
      (∀ t, p t ∈ stdSimplex ℝ ι) ∧ (∀ t, q t ∈ stdSimplex ℝ κ) ∧
      (∀ t, ∀ q' ∈ stdSimplex ℝ κ, p t ⬝ᵥ A *ᵥ q' ≤ p t ⬝ᵥ A *ᵥ q t) ∧
      ∀ u ∈ stdSimplex ℝ ι,
        ∑ t ∈ range T, (p t ⬝ᵥ A *ᵥ q t - u ⬝ᵥ A *ᵥ q t) ≤ C * √T := by
  classical
  obtain ⟨G, hG, hbound⟩ := loss_bound A
  choose best hmem hbest using best_response A
  have h₀ : WithLp.toLp 2 (Pi.single (Classical.arbitrary ι) 1) ∈ simplexE ι :=
    single_mem_stdSimplex ℝ _
  refine ⟨2 * G, by positivity, fun T => ?_⟩
  obtain ⟨x, hx0, hx⟩ := run_exists simplexE_closed simplexE_convex h₀ (2 / (G * √T))
    (fun _ y => WithLp.toLp 2 (A *ᵥ best y.ofLp))
  have h0 : x 0 ∈ simplexE ι := hx0 ▸ h₀
  have hstay := run_stays h0 hx
  refine ⟨fun t => (x t).ofLp, fun t => best (x t).ofLp, hstay, fun t => hmem _,
    fun t => hbest _, ?_⟩
  intro u hu
  have h : ∑ t ∈ range T, inner ℝ (WithLp.toLp 2 (A *ᵥ best (x t).ofLp))
      (x t - WithLp.toLp 2 u) ≤ 2 * G * √T := by
    exact tuned_regret simplexE_convex two_pos hG (fun y hy z hz => simplexE_diam hy hz)
      (fun t => hbound _ (hmem _)) h0 T hx hu
  simp only [inner_sub_right, ← payoff_inner] at h
  exact h
