import Voyage.Optimization.Game

/- # Averages of play

  After `T` rounds each player reports the average of what they played:

      average T p  =  (1/T) • (p 0 + ... + p (T-1))

  Two facts make averages useful. An average of mixed strategies is a mixed
  strategy, because the simplex is convex. And the payoff is linear in each
  player's strategy, so

      payoff of the average  =  average of the payoffs.

  Useful facts:
  - `Convex.sum_mem : Convex ℝ s → (∀ t ∈ I, 0 ≤ w t) → ∑ t ∈ I, w t = 1 →
       (∀ t ∈ I, z t ∈ s) → ∑ t ∈ I, w t • z t ∈ s`
  - `smul_dotProduct r v w : (r • v) ⬝ᵥ w = r • (v ⬝ᵥ w)`
  - `sum_dotProduct s u v : (∑ i ∈ s, u i) ⬝ᵥ v = ∑ i ∈ s, u i ⬝ᵥ v`
  - `smul_eq_mul`, since `r • a` on numbers is `r * a`

  The third theorem is the same computation on the other side of the matrix. It
  is done for you; read it after you finish the second.

  TODO: membership, then linearity in `p`.
-/

open Finset Matrix

variable {ι κ : Type*} [Fintype ι] [Fintype κ]

theorem average_mem {T : ℕ} (hT : 0 < T) {p : ℕ → ι → ℝ}
    (hp : ∀ t, p t ∈ stdSimplex ℝ ι) : average T p ∈ stdSimplex ℝ ι := by
  have hT' : (T : ℝ) ≠ 0 := by positivity
  rw [average, smul_sum]
  exact (convex_stdSimplex ℝ ι).sum_mem (fun t _ => by positivity) (by simp [hT'])
    (fun t _ => hp t)

theorem payoff_average_left (A : Matrix ι κ ℝ) (T : ℕ) (p : ℕ → ι → ℝ) (q : κ → ℝ) :
    average T p ⬝ᵥ A *ᵥ q = (1 / T : ℝ) * ∑ t ∈ range T, p t ⬝ᵥ A *ᵥ q := by
  rw [average, smul_dotProduct, sum_dotProduct, smul_eq_mul]

theorem payoff_average_right (A : Matrix ι κ ℝ) (T : ℕ) (p : ι → ℝ) (q : ℕ → κ → ℝ) :
    p ⬝ᵥ A *ᵥ average T q = (1 / T : ℝ) * ∑ t ∈ range T, p ⬝ᵥ A *ᵥ q t := by
  rw [average, mulVec_smul, dotProduct_smul, smul_eq_mul, dotProduct_mulVec, dotProduct_sum]
  simp only [dotProduct_mulVec]
