-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Lec7.sort_with_a_clock

/- # Sorted, and nothing lost

  What does it mean for a sort to be correct? Two things, and people forget the
  second. The output is in order, and it has the same elements as the input. A
  program that always returns [] passes the first test.

      IsSorted xs := List.Pairwise (· ≤ ·) xs     each entry ≤ all later ones
      ys.Perm xs                                  same elements, any order

  The clock does not matter here. `ret_insertionSort` says that our result is
  the one Mathlib's sort returns, so rewrite with it and use:

  - `List.length_insertionSort r xs : (List.insertionSort r xs).length = xs.length`
  - `List.perm_insertionSort r xs : (List.insertionSort r xs).Perm xs`
  - `List.pairwise_insertionSort r xs : (List.insertionSort r xs).Pairwise r`

  In all three, r is the relation `(· ≤ ·)`.

  TODO: prove both halves, then put them together.
-/

namespace Berkeley.TimeM

variable {α : Type} [LinearOrder α]

theorem length_ret_insertionSort (xs : List α) :
    ⟪insertionSort xs⟫.length = xs.length := by
  rw [ret_insertionSort]
  exact List.length_insertionSort _ xs

theorem insertionSort_perm (xs : List α) : (⟪insertionSort xs⟫).Perm xs := by
  rw [ret_insertionSort]
  exact List.perm_insertionSort (· ≤ ·) xs

theorem insertionSort_sorted (xs : List α) : IsSorted ⟪insertionSort xs⟫ := by
  rw [ret_insertionSort]
  exact List.pairwise_insertionSort (· ≤ ·) xs

theorem insertionSort_correct (xs : List α) :
    IsSorted ⟪insertionSort xs⟫ ∧ (⟪insertionSort xs⟫).Perm xs := by
  exact ⟨insertionSort_sorted xs, insertionSort_perm xs⟩

end Berkeley.TimeM
