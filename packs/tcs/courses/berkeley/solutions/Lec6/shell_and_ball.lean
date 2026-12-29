-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Lec6.one_pattern

/- # Shells make a ball

  A ball is made of shells, one for each exact distance i:

      ball of radius 2  =  { u }  ∪  { distance 1 }  ∪  { distance 2 }

  To count the shell at distance i, choose which i positions change, in
  `Nat.choose n i` ways, then fill them, in (q - 1) ^ i ways:

      shell i      =  Nat.choose n i * (q - 1) ^ i
      ballVol n t q =  ∑ i ∈ Finset.range (t + 1), Nat.choose n i * (q - 1) ^ i

  The course leaves the shell count open. You did the hard part in the last
  mission: `pattern_card u s` counts the words for one set s of positions.
  `Finset.powersetCard i univ` is the collection of all sets with i positions.

  Useful facts:
  - `Finset.mem_powersetCard : s ∈ powersetCard i t ↔ s ⊆ t ∧ s.card = i`
  - `Finset.sum_congr rfl h` changes every term of a sum by `h`
  - `simp` knows that a sum of equal terms is a product

  TODO: place each word in its pattern, add up, then stack the shells.
-/

namespace Berkeley

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

theorem hammingShell_card (u : Codeword n α) (i : ℕ) :
    (Finset.univ.filter (fun v : Codeword n α => hammingDist u v = i)).card =
    Nat.choose n i * (Fintype.card α - 1) ^ i := by
  let pattern : Codeword n α → Finset (Fin n) := fun v => Finset.univ.filter (fun j => u j ≠ v j)
  have hmaps : ∀ v ∈ Finset.univ.filter (fun v : Codeword n α => hammingDist u v = i),
      pattern v ∈ Finset.powersetCard i Finset.univ := by
    intro v hv
    rw [Finset.mem_powersetCard]
    exact ⟨Finset.subset_univ _, (Finset.mem_filter.1 hv).2⟩
  have hfib : ∀ s ∈ Finset.powersetCard i (Finset.univ : Finset (Fin n)),
      ((Finset.univ.filter (fun v : Codeword n α => hammingDist u v = i)).filter
        (fun v => pattern v = s)).card
      = (Fintype.card α - 1) ^ i := by
    intro s hs
    have hsi : s.card = i := (Finset.mem_powersetCard.1 hs).2
    rw [← hsi, ← pattern_card u s, Finset.filter_filter]
    congr 1
    ext v
    simp only [Finset.mem_filter, Finset.mem_univ, true_and]
    refine ⟨fun h => h.2, fun h => ⟨?_, h⟩⟩
    rw [← h]
    rfl
  rw [Finset.card_eq_sum_card_fiberwise (f := pattern) (t := Finset.powersetCard i Finset.univ)
    (fun v hv => hmaps v (Finset.mem_coe.1 hv))]
  rw [Finset.sum_congr rfl hfib]
  simp

theorem hammingBall_card (u : Codeword n α) (r : ℕ) :
    (hammingBall u r).card = ballVol n r (Fintype.card α) := by
  simp only [hammingBall, ballVol]
  have hpart : Finset.univ.filter (fun v : Codeword n α => hammingDist u v ≤ r) =
      (Finset.range (r + 1)).biUnion
        (fun i => Finset.univ.filter (fun v : Codeword n α => hammingDist u v = i)) := by
    ext v
    simp
  rw [hpart, Finset.card_biUnion]
  · apply Finset.sum_congr rfl
    intro i _
    exact hammingShell_card u i
  · intro a _ b _ hab
    simp only [Finset.disjoint_filter]
    intro v _ hva hvb
    exact hab (hva.symm.trans hvb)

end Berkeley
