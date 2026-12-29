-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import Voyage.Berkeley.BitMachines

/- # The machine is right

  Now for all words at once: the machine accepts exactly the words in the
  specification.

      endsWithI.language = endsWithI_lang

  Two sets are equal when they have the same members. `ext w` turns the goal
  into a statement about one word `w`, proved by induction.

      w = []              both say no
      w = [a]             both look at a
      w = a :: b :: w'    both ignore a, and ih settles b :: w'

  The last case is why the proof looks at two letters. A word that starts with
  I may still end with O.

  `rw [← ih]` uses the induction hypothesis from right to left.

  TODO: fill in the five cases.
-/

open Berkeley Bit

theorem endsWithI_language_correct :
    endsWithI.language = endsWithI_lang := by
  ext w
  simp [DFA.language, endsWithI_lang, accepts]
  induction w with
  | nil =>
    simp [endsWithIWord, endsWithI, run]
  | cons a w ih =>
    cases a
    · simp [endsWithI, run]
      cases w with
      | nil =>
        simp [endsWithIWord, run]
      | cons b w' =>
        simp [endsWithIWord]
        simp [run]
        exact ih
    · simp [endsWithI, run]
      cases w with
      | nil =>
        simp [endsWithIWord, run]
      | cons b w' =>
        simp [endsWithIWord]
        rw [← ih]
        simp [endsWithI]
        simp [run]
