import Voyage.Optimization.Game

/- # Weak duality

  A game between two players and a matrix `A`. The row player picks a row `i`, the
  column player a column `j`, and row pays column `A i j`. Both may mix: `p` is a
  probability vector over rows, `q` one over columns. The expected payment is

      pᵀ A q  =  Σ_i Σ_j p_i A_ij q_j,      in Lean  `p ⬝ᵥ A *ᵥ q`

  (`⬝ᵥ` is the dot product, `*ᵥ` is matrix times vector.) The set of mixed
  strategies is `stdSimplex ℝ ι`: all `p : ι → ℝ` with `0 ≤ p i` for every `i`
  and `∑ i, p i = 1`.

  Row wants to pay little, column wants to be paid much. Suppose

      row has a p that never pays more than a        (against any q')
      column has a q that never earns less than b    (against any p')

  Then `b ≤ a`: let them play each other, and look at the one number `pᵀ A q`.

      b  ≤  pᵀ A q  ≤  a

  That is weak duality. The theorem at the end of this planet says that the two
  guarantees can be made to meet.

  Useful fact:
  - `h₁.trans h₂ : a ≤ c`, from `h₁ : a ≤ b` and `h₂ : b ≤ c`

  Credit: the idea of this mission comes from K. Abdel Sadek and M. Bedaywi,
  CS 294-268 final project (Apache-2.0). The statement and proof here differ.

  TODO: use both hypotheses for the pair `p`, `q`.
-/

open Matrix

theorem weak_duality {ι κ : Type*} [Fintype ι] [Fintype κ] (A : Matrix ι κ ℝ)
    {p : ι → ℝ} (hpΔ : p ∈ stdSimplex ℝ ι) {q : κ → ℝ} (hqΔ : q ∈ stdSimplex ℝ κ)
    {a b : ℝ} (hp : ∀ q' ∈ stdSimplex ℝ κ, p ⬝ᵥ A *ᵥ q' ≤ a)
    (hq : ∀ p' ∈ stdSimplex ℝ ι, b ≤ p' ⬝ᵥ A *ᵥ q) :
    b ≤ a := by
  exact (hq p hpΔ).trans (hp q hqΔ)
