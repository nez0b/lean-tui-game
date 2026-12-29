-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 1. MIT.
import Voyage.Berkeley.Lists

/- # Length survives

  A list is either empty or a head stuck onto a shorter list. So induction on
  lists looks just like induction on numbers:

      induction L with
      | nil          => ...      L = []
      | cons x xs ih => ...      L = x :: xs, and ih is the claim for xs

  The definitions:

      myLen []        = 0           myMap f []        = []
      myLen (x :: t)  = 1 + myLen t     myMap f (x :: xs) = f x :: myMap f xs

  Passing `ih` to `simp` lets it rewrite with the induction hypothesis.

  TODO: gluing lists adds their lengths, and `myMap` keeps the length.
-/

open Berkeley

theorem len_append {α : Type} (L M : List α) :
    myLen (L ++ M) = myLen L + myLen M := by
  induction L with
  | nil =>
    simp [myLen]
  | cons x xs ih =>
    simp [myLen, ih, Nat.add_assoc, Nat.add_comm]

theorem len_map {α β : Type} (f : α → β) (L : List α) :
    myLen (myMap f L) = myLen L := by
  induction L with
  | nil =>
    simp [myLen, myMap]
  | cons x xs ih =>
    simp [myLen, myMap, ih]
