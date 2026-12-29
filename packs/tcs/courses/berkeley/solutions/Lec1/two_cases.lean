-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Mathlib.Tactic

/- # Zero or not

  A natural number is built in one of two ways: `0`, or `k + 1` for some `k`.
  `cases n` splits the proof along those lines.

      n : Nat
        ├── zero      show the claim for 0
        └── succ k    show the claim for k + 1

  To prove an "or", pick a side with `left` or `right`.
  To prove an "and", `constructor` gives you both halves as separate goals.
  `a ≠ b` is short for `a = b → False`. If `h` is an impossible equation such
  as `k + 1 = 0`, then `cases h` finishes: there are no cases left.

  TODO: prove both statements.
-/

theorem zero_or_not (n : Nat) : n = 0 ∨ n ≠ 0 := by
  cases n with
  | zero =>
    left
    rfl
  | succ k =>
    right
    intro h
    cases h

theorem make_a_pair (p q : Prop) (hp : p) (hq : q) : p ∧ q := by
  constructor
  · exact hp
  · exact hq
