-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Lec8.add_two_items
import Lec8.read_the_halves

/- # The bound you can drop

  Both halves of the reduction assume h : T ≤ W. The reason is the weight
  2W - T. On natural numbers, subtraction stops at 0, so for a large T this
  weight is not what it says.

  The lecture notes ask for an example where the claim fails without h. Try it,
  and you will not find one. If T > W, then

      no set of items weighs T, so Subset Sum says no
      the item W + T outweighs everything else, so Partition says no

  Both answers are no, and the equivalence holds anyway. Trying to prove a
  claim is a good way to find out which hypotheses it needs.

  Useful facts:
  - `Finset.sum_le_sum_of_subset : S ⊆ S' → ∑ over S ≤ ∑ over S'`
  - `hbig` : the side with the heavy item weighs at least W + T
  - `hadd`, `hTotal` : the two sides add up to the total

  TODO: state the reduction, prove the two bounds, and drop h.
-/

namespace Berkeley

variable {U : Type*} [Fintype U] [DecidableEq U]

theorem SubsetSumToPartitionReduction (w : U → ℕ) (T : ℕ) (h : T ≤ ∑ a, w a) :
    SubsetSum w T ↔ Partition (partitionWeight w T) := by
  exact ⟨SubsetSumToPartitionCompleteness w T h, SubsetSumToPartitionSoundness w T h⟩

theorem target_le_total (w : U → ℕ) (T : ℕ) : SubsetSum w T → T ≤ ∑ a, w a := by
  intro ⟨S, hS⟩
  rw [← hS]
  exact Finset.sum_le_sum_of_subset (Finset.subset_univ S)

theorem partition_target_le (w : U → ℕ) (T : ℕ) :
    Partition (partitionWeight w T) → T ≤ ∑ a, w a := by
  intro ⟨S, hS⟩
  have hTotal : ∑ b, partitionWeight w T b =
      (∑ a, w a) + ((2 * (∑ a, w a) - T) + ((∑ a, w a) + T)) := by
    simp only [Fintype.sum_sum_type, Fintype.sum_bool, partitionWeight]
  have hadd := Finset.sum_add_sum_compl S (partitionWeight w T)
  have hweight : partitionWeight w T (Sum.inr false) = (∑ a, w a) + T := rfl
  by_cases hf : Sum.inr false ∈ S
  · have hbig := Finset.single_le_sum (f := partitionWeight w T) (fun _ _ => Nat.zero_le _) hf
    omega
  · have hbig := Finset.single_le_sum (f := partitionWeight w T) (fun _ _ => Nat.zero_le _)
      (Finset.mem_compl.2 hf)
    omega

theorem reduction_without_bound (w : U → ℕ) (T : ℕ) :
    SubsetSum w T ↔ Partition (partitionWeight w T) := by
  constructor
  · intro hs
    exact SubsetSumToPartitionCompleteness w T (target_le_total w T hs) hs
  · intro hp
    exact SubsetSumToPartitionSoundness w T (partition_target_le w T hp) hp

end Berkeley
