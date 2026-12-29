-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Mathlib.Tactic

/- # One or the other

  To prove `A ∨ B`, choose a side: `left` or `right`.
  To use `h : A ∨ B`, you do not get to choose. You must handle both.

      h : A ∨ B
        ├── inl hA    here hA : A
        └── inr hB    here hB : B

      cases h with
      | inl hA => ...
      | inr hB => ...

  The names are short for "in left" and "in right".

  `proving_or` is done, as a reminder of the first half.

  TODO: swap the sides of an "or", then prove the absorption law
  A ∨ (A ∧ B) ↔ A.
-/

theorem proving_or (A B : Prop) : A → A ∨ B := by
  intro hA
  left
  exact hA

theorem using_or (A B : Prop) : A ∨ B → B ∨ A := by
  intro h
  cases h with
  | inl hA => right; exact hA
  | inr hB => left; exact hB

theorem complex (A B : Prop) : A ∨ (A ∧ B) ↔ A := by
  constructor
  · intro h
    cases h with
    | inl hA => exact hA
    | inr hAB => exact hAB.1
  · intro hA
    left
    exact hA
