-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Voyage.Berkeley.Warmup

/- # Two famous sentences

  This mission is optional and is not graded. It cannot be finished here.

  Stating a theorem and proving it are different jobs, and Lean separates them
  cleanly. Each of these takes a line or two to state.

  Fermat's Last Theorem was proved in the 1990s. The proof is very long, and
  turning it into Lean is a large project run by many people.

  The Collatz conjecture is still open. `collatzMap` halves even numbers and
  sends odd `n` to `3n + 1`. The claim is that every start reaches 1:

      6 → 3 → 10 → 5 → 16 → 8 → 4 → 2 → 1

  The solution to this mission is `sorry` too. We checked.

  TODO: read both statements. Do you agree that they say the right thing?
  What would go wrong in each one if you dropped the `> 0` hypotheses?
-/

open Berkeley

theorem fermatsLastTheorem
    (n a b c : Nat) (hn : n > 2) (ha : a > 0) (hb : b > 0) (hc : c > 0) :
    a ^ n + b ^ n ≠ c ^ n := by
  sorry

theorem collatzConjecture (n : Nat) (h : n > 0) :
    ∃ d : Nat, applyN collatzMap d n = 1 := by
  sorry
