-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Voyage.Berkeley.TimeM

/- # Sort with a clock

  Insertion sort takes one element at a time and puts it where it belongs in
  the part that is already sorted.

      insert 3 into [1, 2, 5, 7]
        3 ≤ 1?  no    1 :: insert 3 [2, 5, 7]
        3 ≤ 2?  no    2 :: insert 3 [5, 7]
        3 ≤ 5?  yes   3 :: 5 :: [7]             3 comparisons

  In a `do` block, `let zs ← m` runs m, names its result `zs`, and adds its
  cost to the total.

  Mathlib already has an insertion sort, without a clock. If ours returns the
  same list, we get all of Mathlib's theorems about it for free:

  - `List.orderedInsert r x xs` is Mathlib's insert
  - `List.insertionSort r xs` is Mathlib's sort
  - `List.insertionSort_cons` unfolds one step of it

  TODO: finish `insert`, then prove that both programs agree with Mathlib.
-/

namespace Berkeley.TimeM

variable {α : Type} [LinearOrder α]

def insert (x : α) : List α → TimeM ℕ (List α)
  | [] => return [x]
  | y :: ys => do
      ✓
      if x ≤ y then
        return x :: y :: ys
      else
        let zs ← insert x ys
        return y :: zs

def insertionSort : List α → TimeM ℕ (List α)
  | [] => return []
  | x :: xs => do
      let ys ← insertionSort xs
      insert x ys

theorem ret_insert (x : α) (xs : List α) :
    ⟪insert x xs⟫ = List.orderedInsert (· ≤ ·) x xs := by
  induction xs with
  | nil => simp [insert]
  | cons y ys ih =>
      by_cases hxy : x ≤ y
      · simp [insert, hxy]
      · simp [insert, hxy, ih]

theorem ret_insertionSort (xs : List α) :
    ⟪insertionSort xs⟫ = List.insertionSort (· ≤ ·) xs := by
  induction xs with
  | nil => simp [insertionSort]
  | cons x xs ih =>
      simp [insertionSort, ih, List.insertionSort_cons, ret_insert]

end Berkeley.TimeM
