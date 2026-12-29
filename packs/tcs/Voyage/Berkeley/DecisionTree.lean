-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Mathlib.Tactic
import Mathlib.Data.Fintype.Pi
import Mathlib.Order.ConditionallyCompleteLattice.Finset

/-! Boolean functions, decision trees and sensitivity: the definitions for Lecture 4. -/

namespace Berkeley

/-- An input of `n` bits, written as a function from positions to bits. -/
abbrev BoolInput (n : ℕ) := Fin n → Bool

/-- A Boolean function on `n` bits. -/
abbrev BoolFn (n : ℕ) := BoolInput n → Bool

variable {n : ℕ}

/-- The number of 1s in the input. -/
def hammingWeight (x : BoolInput n) : ℕ :=
  (Finset.univ.filter (fun i => x i = true)).card

/-- 1 if every bit is 1. -/
def AND (x : BoolInput n) : Bool := hammingWeight x = n

/-- 1 if the number of 1s is odd. -/
def PARITY (x : BoolInput n) : Bool := hammingWeight x % 2 = 1

/-- 1 if more than half of the bits are 1. -/
def MAJORITY (x : BoolInput n) : Bool := hammingWeight x > n / 2

/-- A decision tree: a leaf answers, a node asks for one bit. -/
inductive DecisionTree (n : ℕ) where
  | leaf (val : Bool) : DecisionTree n
  | node (i : Fin n) (left : DecisionTree n) (right : DecisionTree n) : DecisionTree n

namespace DecisionTree

/-- Run the tree on `x`: go right when the bit asked for is 1, left when it is 0. -/
def eval (t : DecisionTree n) (x : BoolInput n) : Bool :=
  match t with
  | .leaf val => val
  | .node i left right => if x i then eval right x else eval left x

/-- `t` gives the same answer as `f` on every input. -/
def computes (t : DecisionTree n) (f : BoolFn n) : Prop :=
  ∀ x : BoolInput n, f x = t.eval x

instance (t : DecisionTree n) (f : BoolFn n) : Decidable (t.computes f) :=
  inferInstanceAs (Decidable (∀ x : BoolInput n, f x = t.eval x))

/-- The number of questions on the worst input. -/
def depth (t : DecisionTree n) : ℕ :=
  match t with
  | .leaf _ => 0
  | .node _ left right => 1 + max (depth left) (depth right)

end DecisionTree

/-- `D(f)`: the smallest depth of a tree that computes `f`. -/
noncomputable def DecisionTreeComplexity (f : BoolFn n) : ℕ :=
  sInf { d | ∃ t : DecisionTree n, t.computes f ∧ t.depth = d }

/-- `x` with bit `i` flipped. -/
def flipBit (x : BoolInput n) (i : Fin n) : BoolInput n :=
  fun j => if j = i then !(x j) else x j

/-- How many single flips of `x` change the value of `f`? -/
def sensitivityAt (f : BoolFn n) (x : BoolInput n) : ℕ :=
  (Finset.univ.filter (fun i => f x ≠ f (flipBit x i))).card

/-- The sensitivity at the worst input. -/
def sensitivity (f : BoolFn n) : ℕ :=
  Finset.univ.sup (fun x => sensitivityAt f x)

/-- The number of questions the tree asks on input `x`. -/
def pathLength (t : DecisionTree n) (x : BoolInput n) : ℕ :=
  match t with
  | .leaf _ => 0
  | .node i l r => 1 + if x i then pathLength r x else pathLength l x

/-- The tree that asks for every bit in the list `is`, whatever the answers. The input `a`
records what it has learned; once the list is used up, the tree answers `f a`. -/
def fullTree (f : BoolFn n) : List (Fin n) → BoolInput n → DecisionTree n
  | [], a => .leaf (f a)
  | i :: is, a =>
      .node i (fullTree f is (Function.update a i false)) (fullTree f is (Function.update a i true))

end Berkeley
