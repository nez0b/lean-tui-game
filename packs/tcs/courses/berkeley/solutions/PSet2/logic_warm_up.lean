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
  constructor
  · intro ⟨hP, hQ⟩; exact ⟨hQ, hP⟩
  · intro ⟨hQ, hP⟩; exact ⟨hP, hQ⟩

theorem exists_five : ∃ n : Nat, n = 5 := by
  exact ⟨5, rfl⟩

theorem forall_elim {α : Type} (P : α → Prop) (y : α) : (∀ x, P x) → P y := by
  intro h
  exact h y

theorem my_unique_zero : ∃! n : Nat, n = 0 := by
  exact ⟨0, rfl, fun y hy => hy⟩

theorem nat_eq_zero_or_not (n : Nat) : n = 0 ∨ n ≠ 0 := by
  by_cases h : n = 0
  · left; exact h
  · right; exact h
