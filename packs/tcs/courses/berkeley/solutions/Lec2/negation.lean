-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Mathlib.Tactic

/- # Not means "leads to False"

  In Lean `¬A` is an abbreviation for `A → False`. Two things follow.

  - To prove `¬A`: `intro hA`, then reach `False`.
  - To use `hnotA : ¬A`: apply it to a proof of `A`, and you have `False`.

  So `¬A → ¬(A ∧ B)` is really a chain of arrows:

      (A → False)  →  (A ∧ B)  →  False
         hnotA          hAB        ← what you owe

  That is why one `intro` can take in both names.

  TODO: prove both. The second is the contrapositive.
-/

theorem proving_negation_1 (A B : Prop) : ¬A → ¬(A ∧ B) := by
  intro hnotA hAB
  exact hnotA hAB.1

theorem proving_negation_2 (A B : Prop) : (A → B) → (¬B → ¬A) := by
  intro hAB hnotB hA
  exact hnotB (hAB hA)
