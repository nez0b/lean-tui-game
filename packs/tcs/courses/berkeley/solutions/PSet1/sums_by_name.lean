-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Voyage.Berkeley.Lists

/- # Lemmas by name

  Mathlib's names follow a pattern, so you can often guess them:

      Nat.add_assoc a b c : a + b + c = a + (b + c)
      Nat.add_comm  a b   : a + b = b + a

  `simp [Nat.add_comm]` hands the lemma to the simplifier for this one call.
  `simp [f]` works for a definition `f` too: it unfolds `f`.

  Problem Set 1 defines its sum so that the last number is left out:

      sumFirstN n  =  0 + 1 + ... + (n - 1)

      def sumFirstN : Nat → Nat
        | 0     => 0
        | k + 1 => sumFirstN k + k

  TODO: prove all four. The last one is a single step of the recursion.
-/

open Berkeley

theorem add_assoc_calc (a b c : Nat) : (a + b) + c = a + (b + c) := by
  simp [Nat.add_assoc]

theorem add_comm_calc (a b : Nat) : a + b = b + a := by
  simp [Nat.add_comm]

theorem add_one_eq_succ (n : Nat) : n + 1 = Nat.succ n := by
  simp

theorem sumFirstN_succ (n : Nat) : sumFirstN (n + 1) = sumFirstN n + n := by
  simp [sumFirstN]
