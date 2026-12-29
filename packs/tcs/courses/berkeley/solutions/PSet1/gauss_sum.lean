-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Voyage.Berkeley.Lists

/- # The sum young Gauss knew

      0 + 1 + ... + (n - 1)  =  n (n - 1) / 2

  As before, multiply by 2 so that nothing gets rounded.

  There is a trap here. On `Nat`, `0 - 1 = 0`, so `n - 1` behaves badly at
  zero, and `ring` cannot see through it. The cure is to split off the small
  cases by hand. Once n = t + 2, Lean can compute (t + 2) - 1 = t + 1.

      n = 0        both sides are 0
      n = 1        both sides are 0
      n = t + 2    use the claim for t + 1, then algebra

  In this proof `Nat.succ t` is simply `t + 1`.

  TODO: the chain is laid out for you. Give the three missing reasons.
-/

open Berkeley

theorem sumOfFirstNFormula (n : Nat) : 2 * sumFirstN n = n * (n - 1) := by
  induction n with
  | zero => simp [sumFirstN]
  | succ k ih =>
    cases k with
    | zero => simp [sumFirstN]
    | succ t =>
      have ih' : 2 * sumFirstN (Nat.succ t) = Nat.succ t * (Nat.succ t - 1) := ih
      calc
        2 * sumFirstN (Nat.succ (Nat.succ t))
          = 2 * (sumFirstN (Nat.succ t) + Nat.succ t) := by
              simp [sumFirstN]
        _ = 2 * sumFirstN (Nat.succ t) + 2 * Nat.succ t := by simp [Nat.mul_add]
        _ = Nat.succ t * (Nat.succ t - 1) + 2 * Nat.succ t := by
              simp [ih']
        _ = Nat.succ t * t + Nat.succ t * 2 := by simp [Nat.mul_comm]
        _ = Nat.succ t * (t + 2) := by
              simp [Nat.mul_add]
        _ = Nat.succ (Nat.succ t) * (Nat.succ (Nat.succ t) - 1) := by
              simp [Nat.mul_comm, Nat.add_comm, Nat.add_left_comm]
