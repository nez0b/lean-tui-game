-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Mathlib.Tactic

/- # Say it, then prove it

  A theorem in Lean is a name, a list of hypotheses, a colon, and a claim:

      theorem inEq (a b c : Nat) (h : b < c) : a + b < a + c := by ...
              ^^^^ ^^^^^^^^^^^^^^^^^^^^^^^^^   ^^^^^^^^^^^^^
              name what you are given          what you owe

  After `by` you give instructions, called tactics. Three to start with:

  - `rfl`      both sides compute to the same thing
  - `exact e`  the term `e` is precisely what is asked for
  - `intro h`  the goal is `P → Q`: assume `P`, call it `h`, now show `Q`

  Useful fact:
  - `Nat.add_lt_add_left : b < c → ∀ a, a + b < a + c`

  TODO: prove all three, using one of the tactics above for each.
-/

theorem simple_math : 2 + 5 = 7 := by
  rfl

theorem inEq (a b c : Nat) (h : b < c) : a + b < a + c := by
  exact Nat.add_lt_add_left h a

/-- If `p` holds, it still holds after you learn `q`. -/
theorem keep_first (p q : Prop) : p → q → p := by
  intro hp _hq
  exact hp
