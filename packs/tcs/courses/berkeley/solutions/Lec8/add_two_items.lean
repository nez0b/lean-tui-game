-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Voyage.Berkeley.Partition

/- # Two extra items

  Two puzzles about weights:

      SubsetSum w T    do some of the items weigh exactly T?
      Partition v      can the items be split into two equal halves?

  A reduction turns each question of the first kind into one of the second
  kind, with the same answer. So a fast program for Partition would give a fast
  program for Subset Sum.

  Here W is the weight of everything. Add two items, of weight 2W - T and W + T.
  The total becomes 4W, so each half must weigh 2W.

      S, weight T  │ rest, weight W - T
      + (2W - T)   │ + (W + T)
      ─────────────┼───────────────────
           2W      │      2W

  The type `U ⊕ Bool` holds the old items `Sum.inl a` and the two new ones,
  `Sum.inr true` (2W - T) and `Sum.inr false` (W + T).

  Useful facts:
  - `Fintype.sum_sum_type`, `Fintype.sum_bool` split a sum over `U ⊕ Bool`
  - `Finset.sum_add_sum_compl S f : ∑ over S + ∑ over Sᶜ = ∑ over all`

  TODO: weigh the left half, weigh everything, and compare.
-/

namespace Berkeley

variable {U : Type*} [Fintype U] [DecidableEq U]

theorem SubsetSumToPartitionCompleteness (w : U → ℕ) (T : ℕ) (h : T ≤ ∑ a, w a) :
    SubsetSum w T → Partition (partitionWeight w T) := by
  intro ⟨S, hS⟩
  let S' := S.image Sum.inl ∪ {Sum.inr true}
  refine ⟨S', ?_⟩
  have hDisj : Disjoint (S.image Sum.inl) ({Sum.inr true} : Finset (U ⊕ Bool)) := by simp
  have hLHS : ∑ b ∈ S', partitionWeight w T b = 2 * (∑ a, w a) := by
    rw [Finset.sum_union hDisj,
        Finset.sum_image (fun a _ b _ hab => Sum.inl.inj hab),
        Finset.sum_singleton]
    simp only [partitionWeight]
    rw [hS]
    omega
  have hTotal : ∑ b : U ⊕ Bool, partitionWeight w T b = 4 * (∑ a, w a) := by
    simp only [Fintype.sum_sum_type, Fintype.sum_bool, partitionWeight]
    omega
  have hadd := Finset.sum_add_sum_compl S' (partitionWeight w T)
  rw [hTotal] at hadd
  omega

end Berkeley
