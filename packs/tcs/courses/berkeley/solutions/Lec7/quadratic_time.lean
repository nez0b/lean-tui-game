-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Lec7.sort_with_a_clock
import Lec7.sorted_and_complete

/- # At most n squared

  Now read the clock. One insert into a list of length n makes at most n
  comparisons. Sorting n + 1 elements sorts n of them, then inserts one:

      timeInsertionSortRec 0       = 0
      timeInsertionSortRec (n + 1) = timeInsertionSortRec n + n

      list of length 5:   0 + 1 + 2 + 3 + 4 = 10   at most

  The exact worst case is n(n - 1)/2. We settle for the simpler bound n * n.

  The plan has three steps, and the last theorem chains them:

      time of the sort  ≤  the recurrence  ≤  n * n

  Useful facts:
  - `length_ret_insertionSort xs : ⟪insertionSort xs⟫.length = xs.length`
  - `le_trans : a ≤ b → b ≤ c → a ≤ c`
  - `nlinarith` proves inequalities that need a product of hypotheses

  TODO: bound one insert, then the recurrence, then the sort.
-/

namespace Berkeley.TimeM

variable {α : Type} [LinearOrder α]

theorem time_insert_le (x : α) (xs : List α) : (insert x xs).time ≤ xs.length := by
  induction xs with
  | nil => simp [insert]
  | cons y ys ih =>
      by_cases hxy : x ≤ y
      · simp [insert, hxy]
      · simp [insert, hxy]
        omega

theorem time_insertionSort_le_rec (xs : List α) :
    (insertionSort xs).time ≤ timeInsertionSortRec xs.length := by
  induction xs with
  | nil => simp [insertionSort, timeInsertionSortRec]
  | cons x xs ih =>
      have hins : (insert x ⟪insertionSort xs⟫).time ≤ xs.length := by
        have h := time_insert_le x ⟪insertionSort xs⟫
        rw [length_ret_insertionSort] at h
        exact h
      simp only [insertionSort, timeInsertionSortRec, time_bind, List.length_cons]
      omega

theorem timeInsertionSortRec_le_sq (n : Nat) : timeInsertionSortRec n ≤ n * n := by
  induction n with
  | zero => simp [timeInsertionSortRec]
  | succ n ih =>
      simp only [timeInsertionSortRec]
      nlinarith

theorem time_insertionSort_le_sq (xs : List α) :
    (insertionSort xs).time ≤ xs.length * xs.length := by
  exact le_trans (time_insertionSort_le_rec xs) (timeInsertionSortRec_le_sq xs.length)

end Berkeley.TimeM
