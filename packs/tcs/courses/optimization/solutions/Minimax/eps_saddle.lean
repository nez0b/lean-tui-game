import Minimax.no_regret_play
import Minimax.average_play

/- # Almost a saddle point

  Let P and Q be the averages of the run from "Learning to play". For any p'
  and q':

      Pᵀ A q'  =  (1/T) Σ_t p_tᵀ A q'
               ≤  (1/T) Σ_t p_tᵀ A q_t                 (q_t is a best response)
               ≤  (1/T) ( Σ_t p'ᵀ A q_t + C √T )       (row has small regret)
               =  p'ᵀ A Q + C/√T

  Take `T` so large that `C/√T ≤ ε`. Then

      Pᵀ A q'  ≤  p'ᵀ A Q + ε       for all p' and q':

  whatever column tries against P, and whatever row tries against Q, the two
  results are never more than ε the wrong way around. That is an ε-approximate
  saddle point. An algorithm found it.

  Useful facts:
  - `hbest t q' hq' : p t ⬝ᵥ A *ᵥ q' ≤ p t ⬝ᵥ A *ᵥ q t`
  - `hreg p' hp' : ∑ t ∈ range T, (p t ⬝ᵥ A *ᵥ q t - p' ⬝ᵥ A *ᵥ q t) ≤ C * √T`
  - `sum_sub_distrib` splits a sum of differences
  - `payoff_average_left` and `payoff_average_right` move averages out

  Credit: averaging a no-regret run follows K. Abdel Sadek and M. Bedaywi,
  CS 294-268 final project (Apache-2.0). They use Hedge as the learner.

  TODO: the number of rounds and the bound `small` are arithmetic and done. Prove
  the two inequalities on sums, then combine them.
-/

open Finset Matrix

theorem eps_saddle {ι κ : Type*} [Fintype ι] [Fintype κ] [Nonempty ι] [Nonempty κ]
    (A : Matrix ι κ ℝ) {ε : ℝ} (hε : 0 < ε) :
    ∃ p ∈ stdSimplex ℝ ι, ∃ q ∈ stdSimplex ℝ κ,
      ∀ p' ∈ stdSimplex ℝ ι, ∀ q' ∈ stdSimplex ℝ κ,
        p ⬝ᵥ A *ᵥ q' ≤ p' ⬝ᵥ A *ᵥ q + ε := by
  obtain ⟨C, hC, play⟩ := no_regret_play A
  -- enough rounds: T > (C / ε)²
  obtain ⟨T, hT⟩ := exists_nat_gt ((C / ε)^2)
  have hT' : (0 : ℝ) < T := lt_of_le_of_lt (by positivity) hT
  have hTpos : 0 < T := by exact_mod_cast hT'
  have small : C * √T ≤ ε * T := by
    have h1 : C / ε ≤ √T := Real.le_sqrt_of_sq_le hT.le
    have h2 : √(T : ℝ) * √T = T := Real.mul_self_sqrt hT'.le
    rw [div_le_iff₀ hε] at h1
    nlinarith [Real.sqrt_nonneg (T : ℝ)]
  obtain ⟨p, q, hp, hq, hbest, hreg⟩ := play T
  refine ⟨average T p, average_mem hTpos hp, average T q, average_mem hTpos hq, ?_⟩
  intro p' hp' q' hq'
  have h1 : ∑ t ∈ range T, p t ⬝ᵥ A *ᵥ q' ≤ ∑ t ∈ range T, p t ⬝ᵥ A *ᵥ q t := by
    exact sum_le_sum fun t _ => hbest t q' hq'
  have h2 : ∑ t ∈ range T, p t ⬝ᵥ A *ᵥ q t
      ≤ ∑ t ∈ range T, p' ⬝ᵥ A *ᵥ q t + ε * T := by
    have h := hreg p' hp'
    rw [sum_sub_distrib] at h
    linarith
  have e : 1 / (T : ℝ) * (∑ t ∈ range T, p' ⬝ᵥ A *ᵥ q t + ε * T)
      = 1 / (T : ℝ) * ∑ t ∈ range T, p' ⬝ᵥ A *ᵥ q t + ε := by field_simp
  rw [payoff_average_left, payoff_average_right, ← e]
  gcongr
  linarith
