-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Mathlib.Tactic

/- # Yes or no

  `by_cases h : P` splits the proof on whether `P` holds.

      by_cases h : P
        ├── h : P
        └── h : ¬P

  Which `P` may you use? Any at all.

  - If Lean has a program that decides `P` (for `x = 0` it does), it uses that.
  - If not, it uses the classical axiom that every statement is true or false.
    The proof still goes through. You just cannot run it as a program.

  The course notes suggest that `by_cases` fails on an undecidable `P`. It does
  not. `P` below is a completely unknown statement, and it works.

  `contradiction` closes any goal once you have both `hP : P` and `hnotP : ¬P`.

  TODO: prove all three.
-/

theorem zero_or_not (x : Nat) : x = 0 ∨ x ≠ 0 := by
  by_cases h : x = 0
  · left; exact h
  · right; exact h

theorem always_one_or_the_other (P : Prop) : P ∨ ¬P := by
  by_cases h : P
  · left; exact h
  · right; exact h

theorem process_of_elimination (P Q : Prop) (h : P ∨ Q) : ¬P → Q := by
  intro hnotP
  cases h with
  | inl hP => contradiction
  | inr hQ => exact hQ
