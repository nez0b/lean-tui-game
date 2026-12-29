-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Mathlib.Tactic

/- # Two halves

  "And" and "if and only if" are both pairs.

                 to prove it           to use it
      A ∧ B      constructor           h.1 : A        h.2 : B
      A ↔ B      constructor           h.mp : A → B   h.mpr : B → A

  `constructor` leaves two goals. Mark each with a dot so the reader can see
  where one ends and the next begins:

      constructor
      · exact ...
      · exact ...

  The names `mp` and `mpr` come from modus ponens, forwards and reversed.

  TODO: prove a pair, use a pair, prove an iff, use an iff.
-/

theorem proving_iff (A : Prop) : A ↔ A := by
  sorry

theorem using_iff (A B : Prop) : (A ↔ B) → B → A := by
  intro hAB hB
  sorry

theorem proving_and (A B : Prop) : A → (A → B) → A ∧ B := by
  intro hA hAB
  sorry

theorem using_and (A B : Prop) : A ∧ B → A ∨ B := by
  intro h
  sorry
