-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Mathlib.Tactic

/- # The right tool

  Four statements that look alike, and four different ways to do them.

      rw        you choose the lemma and the place
      ring      polynomial identities, no hypotheses used
      linarith  linear facts, hypotheses used

  `rw` is the most work and gives you the most control. `rw [Nat.add_comm]`
  rewrites the first sum it finds, which may not be the one you meant. Name the
  numbers to aim it: `rw [Nat.add_comm a b]` turns `a + b` into `b + a`.

  Useful facts:
  - `Nat.mul_add a b c : a * (b + c) = a * b + a * c`
  - `Nat.add_assoc a b c : a + b + c = a + (b + c)`

  TODO: use `rw` for the first two, then let the machines do the rest.
-/

theorem spread_out (a b c : Nat) : a * (b + c) = a * b + a * c := by
  rw [Nat.mul_add]

theorem reshuffle (a b c : Nat) : a + b + c = b + (a + c) := by
  rw [Nat.add_comm a b]
  rw [Nat.add_assoc]

theorem square_it (a b : Nat) : (a + b) * (a + b) = a * a + 2 * a * b + b * b := by
  ring

theorem little_room (x y : Nat) (h1 : x + y = 10) (h2 : x ≥ 7) : y ≤ 3 := by
  linarith
