-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lectures 1 and 2. MIT.
import Mathlib.Tactic

/-! Small definitions shared by the missions of Lectures 1 and 2. -/

namespace Berkeley

/-- The square of `x`, in anything that can be multiplied. -/
def square {α : Type} [Mul α] (x : α) := x * x

/-- `sumSeq f n = f 0 + f 1 + ... + f n`. The last term is included. -/
def sumSeq {α : Type} [Add α] (f : Nat → α) (n : Nat) :=
  match n with
  | 0 => f 0
  | d + 1 => sumSeq f d + f (d + 1)

/-- One step of the Collatz map: halve an even number, send odd `n` to `3n + 1`. -/
def collatzMap (n : Nat) : Nat :=
  if n % 2 == 0 then n / 2 else 3 * n + 1

/-- Apply `f` to `n`, `d` times in a row. -/
def applyN (f : Nat → Nat) (d n : Nat) : Nat :=
  match d with
  | 0 => n
  | k + 1 => applyN f k (f n)

/-- Days of the week. -/
inductive Day where
  | sunday
  | monday
  | tuesday
  | wednesday
  | thursday
  | friday
  | saturday

namespace Day

def next (day : Day) : Day :=
  match day with
  | sunday => monday
  | monday => tuesday
  | tuesday => wednesday
  | wednesday => thursday
  | thursday => friday
  | friday => saturday
  | saturday => sunday

def previous (day : Day) : Day :=
  match day with
  | sunday => saturday
  | monday => sunday
  | tuesday => monday
  | wednesday => tuesday
  | thursday => wednesday
  | friday => thursday
  | saturday => friday

end Day

/-- A binary tree with a number at every node. -/
inductive BinTree where
  | empty : BinTree
  | node (val : Nat) (left : BinTree) (right : BinTree) : BinTree

/-- Swap left and right at every node. -/
def mirror (t : BinTree) : BinTree :=
  match t with
  | .empty => .empty
  | .node n l r => .node n (mirror r) (mirror l)

end Berkeley
