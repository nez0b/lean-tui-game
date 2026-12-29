import Minimax.eps_saddle

/- # Boss: von Neumann's minimax theorem

  Every finite matrix game has a value (1928). There are a number `v` and mixed
  strategies `p` and `q` such that

      p  never pays more than v,  whatever column does
      q  never earns less than v, whatever row does.

  You can already get within ε of this, for every ε > 0. Now let ε go to zero.

      ε = 1, 1/2, 1/3, ...    gives pairs  (p 0, q 0), (p 1, q 1), (p 2, q 2), ...

  The pairs live in a compact set, so a subsequence `φ` converges to a pair `z`
  that still consists of mixed strategies. Payoffs are continuous, so in

      (p (φ n))ᵀ A q'  ≤  p'ᵀ A (q (φ n))  +  1/(φ n + 1)

  both sides converge, the error disappears, and the inequality survives:

      z.1ᵀ A q'  ≤  p'ᵀ A z.2        for all p' and q'.

  That is an exact saddle point, and its payoff is the value `v`.

  Useful facts:
  - `h n p' hp' q' hq'`, the ε-saddle inequality for `ε = 1 / (n + 1)`
  - `hleft q'` and `hright p'`, the limits of the two sides (prepared for you)
  - `le_of_tendsto_of_tendsto' : Tendsto a l (𝓝 x) → Tendsto b l (𝓝 y) →
       (∀ n, a n ≤ b n) → x ≤ y`
  - `hz.1 : z.1 ∈ stdSimplex ℝ ι` and `hz.2 : z.2 ∈ stdSimplex ℝ κ`

  The only assumption is that each player has at least one move.

  TODO: pass to the limit, then read off `v`, `p` and `q` from the saddle point.
-/

open Filter Topology Matrix

theorem von_neumann {ι κ : Type*} [Fintype ι] [Fintype κ] [Nonempty ι] [Nonempty κ]
    (A : Matrix ι κ ℝ) :
    ∃ v : ℝ, ∃ p ∈ stdSimplex ℝ ι, ∃ q ∈ stdSimplex ℝ κ,
      (∀ q' ∈ stdSimplex ℝ κ, p ⬝ᵥ A *ᵥ q' ≤ v) ∧
      (∀ p' ∈ stdSimplex ℝ ι, v ≤ p' ⬝ᵥ A *ᵥ q) := by
  have hε : ∀ n : ℕ, (0 : ℝ) < 1 / (n + 1) := fun n => by positivity
  choose p hp q hq h using fun n : ℕ => eps_saddle A (hε n)
  obtain ⟨z, hz, φ, hφ, hlim⟩ :=
    ((isCompact_stdSimplex ι).prod (isCompact_stdSimplex κ)).tendsto_subseq
      (x := fun n => (p n, q n)) (fun n => ⟨hp n, hq n⟩)
  have hleft : ∀ q', Tendsto (fun n => p (φ n) ⬝ᵥ A *ᵥ q') atTop (𝓝 (z.1 ⬝ᵥ A *ᵥ q')) := by
    intro q'
    have hc : Continuous fun w : (ι → ℝ) × (κ → ℝ) => w.1 ⬝ᵥ A *ᵥ q' := by fun_prop
    exact (hc.tendsto z).comp hlim
  have hright : ∀ p', Tendsto (fun n => p' ⬝ᵥ A *ᵥ q (φ n) + 1 / ((φ n : ℝ) + 1)) atTop
      (𝓝 (p' ⬝ᵥ A *ᵥ z.2)) := by
    intro p'
    have hc : Continuous fun w : (ι → ℝ) × (κ → ℝ) => p' ⬝ᵥ A *ᵥ w.2 := by fun_prop
    simpa using ((hc.tendsto z).comp hlim).add
      (tendsto_one_div_add_atTop_nhds_zero_nat.comp hφ.tendsto_atTop)
  have hsaddle : ∀ p' ∈ stdSimplex ℝ ι, ∀ q' ∈ stdSimplex ℝ κ,
      z.1 ⬝ᵥ A *ᵥ q' ≤ p' ⬝ᵥ A *ᵥ z.2 := by
    intro p' hp' q' hq'
    exact le_of_tendsto_of_tendsto' (hleft q') (hright p')
      (fun n => h (φ n) p' hp' q' hq')
  exact ⟨z.1 ⬝ᵥ A *ᵥ z.2, z.1, hz.1, z.2, hz.2, fun q' hq' => hsaddle _ hz.1 _ hq',
    fun p' hp' => hsaddle _ hp' _ hz.2⟩
