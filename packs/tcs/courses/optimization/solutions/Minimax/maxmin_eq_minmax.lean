import Minimax.von_neumann

/- # Max-min equals min-max

  The same theorem in the notation of textbooks:

      max_q min_p pᵀ A q   =   min_p max_q pᵀ A q

  In Lean the maximum over the simplex is a supremum, `⨆ q : stdSimplex ℝ κ, ...`,
  and the minimum is an infimum `⨅`. (Compactness makes both attained.) An
  element `q` of that type is a vector together with a proof, and `q.1` is the
  vector.

      ≤   whoever moves second has the advantage: weak duality again
      ≥   min_p max_q  ≤  max_q pᵀAq  ≤  v  ≤  min_p pᵀAq  ≤  max_q min_p,
          with the strategies p and q of von Neumann's theorem

  Useful facts, where every bound needs a proof that the values are bounded:
  - `ciSup_le : (∀ i, f i ≤ a) → ⨆ i, f i ≤ a`
  - `le_ciInf : (∀ i, a ≤ f i) → a ≤ ⨅ i, f i`
  - `le_ciSup : BddAbove (Set.range f) → ∀ i, f i ≤ ⨆ i, f i`
  - `ciInf_le : BddBelow (Set.range f) → ∀ i, ⨅ i, f i ≤ f i`

  The four boundedness proofs are supplied: `below`, `above`, `belowMax` and
  `aboveMin`.

  TODO: weak duality, then the four steps of the chain.
-/

open Matrix

theorem maxmin_eq_minmax {ι κ : Type*} [Fintype ι] [Fintype κ] [Nonempty ι] [Nonempty κ]
    (A : Matrix ι κ ℝ) :
    ⨆ q : stdSimplex ℝ κ, ⨅ p : stdSimplex ℝ ι, p.1 ⬝ᵥ A *ᵥ q.1
      = ⨅ p : stdSimplex ℝ ι, ⨆ q : stdSimplex ℝ κ, p.1 ⬝ᵥ A *ᵥ q.1 := by
  obtain ⟨v, p, hp, q, hq, hpv, hqv⟩ := von_neumann A
  have : Nonempty (stdSimplex ℝ ι) := ⟨⟨p, hp⟩⟩
  have : Nonempty (stdSimplex ℝ κ) := ⟨⟨q, hq⟩⟩
  have below : ∀ q : stdSimplex ℝ κ,
      BddBelow (Set.range fun p : stdSimplex ℝ ι => p.1 ⬝ᵥ A *ᵥ q.1) :=
    fun q => (isCompact_range (by fun_prop)).bddBelow
  have above : ∀ p : stdSimplex ℝ ι,
      BddAbove (Set.range fun q : stdSimplex ℝ κ => p.1 ⬝ᵥ A *ᵥ q.1) :=
    fun p => (isCompact_range (by fun_prop)).bddAbove
  have belowMax : BddBelow (Set.range fun p : stdSimplex ℝ ι =>
      ⨆ q : stdSimplex ℝ κ, p.1 ⬝ᵥ A *ᵥ q.1) :=
    ⟨v, by rintro _ ⟨p', rfl⟩; exact (hqv p' p'.2).trans (le_ciSup (above p') ⟨q, hq⟩)⟩
  have aboveMin : BddAbove (Set.range fun q : stdSimplex ℝ κ =>
      ⨅ p : stdSimplex ℝ ι, p.1 ⬝ᵥ A *ᵥ q.1) :=
    ⟨v, by rintro _ ⟨q', rfl⟩; exact (ciInf_le (below q') ⟨p, hp⟩).trans (hpv q' q'.2)⟩
  apply le_antisymm
  · exact ciSup_le fun q => le_ciInf fun p =>
      (ciInf_le (below q) p).trans (le_ciSup (above p) q)
  · calc ⨅ p : stdSimplex ℝ ι, ⨆ q : stdSimplex ℝ κ, p.1 ⬝ᵥ A *ᵥ q.1
        ≤ ⨆ q : stdSimplex ℝ κ, p ⬝ᵥ A *ᵥ q.1 := by
          exact ciInf_le belowMax ⟨p, hp⟩
      _ ≤ v := by
          exact ciSup_le fun q' => hpv q' q'.2
      _ ≤ ⨅ p : stdSimplex ℝ ι, p.1 ⬝ᵥ A *ᵥ q := by
          exact le_ciInf fun p' => hqv p' p'.2
      _ ≤ ⨆ q : stdSimplex ℝ κ, ⨅ p : stdSimplex ℝ ι, p.1 ⬝ᵥ A *ᵥ q.1 := by
          exact le_ciSup aboveMin ⟨q, hq⟩
