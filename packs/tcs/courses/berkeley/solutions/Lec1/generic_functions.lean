-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Mathlib.Tactic

/- # One function, many types

  Function arguments come in three kinds of brackets:

      def genericAdd {α : Type} [Add α] (a b : α) : α

      {α : Type}   Lean works it out, here from the type of a and b
      [Add α]      Lean looks it up: how do we add in α?
      (a b : α)    you supply these

  Leave out `[Add α]` and Lean refuses to compile `a + b`: nobody has said
  that things of type `α` can be added. This is a type class, close to a
  trait in Rust or a type class in Haskell.

  `sumSeq f n` is the sum  f 0 + f 1 + ... + f n. The last term is included.
  It is defined by recursion on `n`: say what happens at `0`, then say how to
  get `d + 1` from `d`.

  TODO: fill in the three bodies. The checks try them on real numbers.
-/

def genericAdd {α : Type} [Add α] (a b : α) : α :=
  a + b

def square {α : Type} [Mul α] (x : α) : α :=
  x * x

def sumSeq {α : Type} [Add α] (f : Nat → α) (n : Nat) : α :=
  match n with
  | 0 => f 0
  | d + 1 =>
    sumSeq f d + f (d + 1)
