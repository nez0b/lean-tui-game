-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Voyage.Berkeley.Partition

/- # And back again

  A reduction must work in both directions. Otherwise the new question could be
  answered yes when the old one is no. The usual names are:

      completeness   a solution of the old gives one of the new   (done)
      soundness      a solution of the new gives one of the old   (now)

  Someone hands you a half S of weight 2W. Which extra items are in it?

      2W - T    W + T     old items in S weigh     so
        yes       no      T                        take them
        no        yes     W - T                    take the other old items
        yes       yes     -W, so W = T = 0         take nothing
        no        no      2W, so W = T = 0         take nothing

  `SU` is the set of old items in S. The equation `hEq` has an `if` for each
  extra item, already resolved in each case.

  Useful facts:
  - `⟨X, proof⟩` proves `SubsetSum w T` for the set `X`
  - `Finset.univ \ SU` is the set of old items not in S

  TODO: name the set in each of the four cases.
-/

namespace Berkeley

variable {U : Type*} [Fintype U] [DecidableEq U]

theorem SubsetSumToPartitionSoundness (w : U → ℕ) (T : ℕ) (h : T ≤ ∑ a, w a) :
    Partition (partitionWeight w T) → SubsetSum w T := by
  intro ⟨S, hS⟩
  let SU : Finset U := Finset.univ.filter (fun a => Sum.inl a ∈ S)
  have hTotal : ∑ b : U ⊕ Bool, partitionWeight w T b = 4 * (∑ a, w a) := by
    simp only [Fintype.sum_sum_type, Fintype.sum_bool, partitionWeight]
    omega
  have hEq : ∑ a ∈ SU, w a +
      (if Sum.inr true ∈ S then 2 * (∑ a, w a) - T else 0) +
      (if Sum.inr false ∈ S then (∑ a, w a) + T else 0) = 2 * (∑ a, w a) := by
    have hadd := Finset.sum_add_sum_compl S (partitionWeight w T)
    rw [hTotal] at hadd
    have hsplit : ∑ b ∈ S, partitionWeight w T b = ∑ a ∈ SU, w a +
        (if Sum.inr true ∈ S then 2 * (∑ a, w a) - T else 0) +
        (if Sum.inr false ∈ S then (∑ a, w a) + T else 0) := by
      have h1 : ∑ b ∈ S, partitionWeight w T b =
          ∑ b, if b ∈ S then partitionWeight w T b else 0 := by
        simp [Finset.sum_ite_mem]
      rw [h1, Fintype.sum_sum_type, Fintype.sum_bool, Finset.sum_filter]
      simp only [partitionWeight]
      ring
    omega
  have hrest : ∑ a ∈ Finset.univ \ SU, w a + ∑ a ∈ SU, w a = ∑ a, w a :=
    Finset.sum_sdiff (Finset.subset_univ SU)
  by_cases ht : Sum.inr true ∈ S
  · by_cases hf : Sum.inr false ∈ S
    · rw [if_pos ht, if_pos hf] at hEq
      exact ⟨∅, by simp; omega⟩
    · rw [if_pos ht, if_neg hf] at hEq
      exact ⟨SU, by omega⟩
  · by_cases hf : Sum.inr false ∈ S
    · rw [if_neg ht, if_pos hf] at hEq
      exact ⟨Finset.univ \ SU, by omega⟩
    · rw [if_neg ht, if_neg hf] at hEq
      exact ⟨∅, by simp; omega⟩

end Berkeley
