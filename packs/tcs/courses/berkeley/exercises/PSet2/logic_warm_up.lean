-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import Mathlib.Tactic

/- # Five quick ones

  A reminder of the logic from last time, before the real work starts.

      ⟨hP, hQ⟩           builds a pair, an ∃, or an ∃!
      intro ⟨hP, hQ⟩     assumes a pair and splits it at once
      h y                uses  h : ∀ x, P x  at the point y
      by_cases h : P     two goals, one with h : P and one with h : ¬P

  A one-line proof can also be a plain term. `fun y hy => hy` is the function
  that takes `y` and `hy` and gives `hy` back.

  TODO: prove all five.
-/

theorem my_and_comm (P Q : Prop) : P ∧ Q ↔ Q ∧ P := by
  sorry

theorem exists_five : ∃ n : Nat, n = 5 := by
  sorry

theorem forall_elim {α : Type} (P : α → Prop) (y : α) : (∀ x, P x) → P y := by
  sorry

theorem my_unique_zero : ∃! n : Nat, n = 0 := by
  sorry

theorem nat_eq_zero_or_not (n : Nat) : n = 0 ∨ n ≠ 0 := by
  sorry
