-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Mathlib.Tactic

/-! Recursive functions on numbers and lists, for Problem Set 1. -/

namespace Berkeley

/-- `sumFirstN n = 0 + 1 + ... + (n - 1)`: the first `n` numbers, so `n` itself is left out. -/
def sumFirstN (n : Nat) : Nat :=
  match n with
  | 0 => 0
  | k + 1 => sumFirstN k + k

/-- The length of a list. -/
def myLen {α : Type} (L : List α) : Nat :=
  match L with
  | [] => 0
  | _ :: t => 1 + myLen t

/-- Apply `f` to every element. -/
def myMap {α β : Type} (f : α → β) (L : List α) : List β :=
  match L with
  | [] => []
  | x :: xs => f x :: myMap f xs

/-- Reverse a list: reverse the tail, then put the head at the end. -/
def myRev {α : Type} (L : List α) : List α :=
  match L with
  | [] => []
  | x :: xs => myRev xs ++ [x]

end Berkeley
