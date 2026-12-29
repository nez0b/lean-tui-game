-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Mathlib.Tactic

/- # Zero or a successor

  Every number is `0` or `k + 1`. Every list is `[]` or `x :: xs`. This is what
  the types were built from, so `cases` is all you need.

  "There is a `k` such that ..." is proved by naming one:

      ⟨k, proof⟩          for   ∃ k, P k
      ⟨x, xs, proof⟩      for   ∃ x xs, P x xs

  With `refine ⟨k, ?_⟩` you can give the witness now and the proof afterwards.

  TODO: prove both.
-/

theorem nat_zero_or_succ (n : Nat) : n = 0 ∨ ∃ k, n = k + 1 := by
  cases n with
  | zero =>
    left
    rfl
  | succ k =>
    right
    exact ⟨k, rfl⟩

theorem list_nil_or_cons {α : Type} (L : List α) :
    L = [] ∨ ∃ x xs, L = x :: xs := by
  cases L with
  | nil =>
    left
    rfl
  | cons x xs =>
    right
    exact ⟨x, xs, rfl⟩
