-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Lec4.never_more_than_n
import Lec4.the_best_tree

/- # AND needs every bit

  Can a clever tree compute AND on n bits without reading all of them? On many
  inputs, yes. In the worst case, no.

  Look at the input 11...1. AND says 1. Flip any single bit and AND says 0.
  All n bits are sensitive, so

      n  =  s(AND)  ≤  D(AND)  ≤  n

  and everything is equal. A lower bound on every possible algorithm, from one
  input.

  `@AND n` is AND with its hidden argument n written out.

  Useful facts:
  - `Finset.le_sup (f := f) : b ∈ s → f b ≤ s.sup f`
  - `Finset.mem_univ a : a ∈ Finset.univ`
  - your own bounds from the last three missions

  TODO: evaluate AND at 11...1, collect the sensitivity, then close the circle.
-/

open Berkeley

variable {n : ℕ}

theorem and_all_true : AND (fun _ : Fin n => true) = true := by
  simp [AND, hammingWeight]

theorem and_one_flipped (i : Fin n) : AND (flipBit (fun _ => true) i) = false := by
  have h : hammingWeight (flipBit (fun _ : Fin n => true) i) < Fintype.card (Fin n) := by
    apply Finset.card_lt_univ_of_notMem (x := i)
    simp [flipBit]
  simp at h
  simp [AND, h.ne]

theorem sensitivityAnd : n = sensitivity (@AND n) := by
  have h : sensitivityAt (@AND n) (fun _ => true) = n := by
    simp [sensitivityAt, and_all_true, and_one_flipped]
  apply le_antisymm
  · calc n = sensitivityAt (@AND n) (fun _ => true) := h.symm
      _ ≤ sensitivity (@AND n) := by
          exact Finset.le_sup (f := sensitivityAt (@AND n)) (Finset.mem_univ _)
  · exact SensitivityTrivialUpperBound (@AND n)

theorem DecisionTreeComplexityAnd : DecisionTreeComplexity (@AND n) = n := by
  apply Nat.eq_iff_le_and_ge.mpr
  constructor
  · exact DecisionTreeTrivialUpperBound (@AND n)
  · calc
      n = sensitivity (@AND n) := sensitivityAnd
      _ ≤ DecisionTreeComplexity (@AND n) := sensitivityLeDecisionTreeComplexity_V2 (@AND n)
