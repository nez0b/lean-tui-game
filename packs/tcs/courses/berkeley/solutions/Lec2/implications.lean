-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Mathlib.Tactic

/- # A proof is a function

  A proof of `P → Q` is a function that turns proofs of `P` into proofs of `Q`.
  Here is one fact, written as a program and then with tactics:

      theorem mp1 (P Q : Prop) (hP : P) (hPQ : P → Q) : Q := hPQ hP
      theorem mp2 (P Q : Prop) (hP : P) (hPQ : P → Q) : Q := by exact hPQ hP

  Both produce the same proof. Tactics are a way to write the program from the
  outside in, with Lean showing you the hole that is left.

  `A → (B → C)` is a function of two arguments, so `hABC hA hB` is a proof of C.

  TODO: three facts about arrows. The last one is a small type puzzle: the
  only way to make a `C` is `hABC`, so ask what it still needs.
-/

theorem imp_1 (A B : Prop) : A → (B → A) := by
  intro hA _hB
  exact hA

theorem imp_2 (A B : Prop) : A → (A → B) → B := by
  intro hA hAB
  exact hAB hA

theorem imp_3 (A B C : Prop) : (A → (B → C)) → ((A → B) → (A → C)) := by
  intro hABC hAB hA
  exact hABC hA (hAB hA)
