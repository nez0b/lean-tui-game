-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Lec4.ask_everything

/- # Never more than n

  The decision tree complexity is the depth of the best tree:

      D(f) = sInf { d | ∃ t, t.computes f ∧ t.depth = d }

  `sInf` of a set of natural numbers is its least element. To show D(f) ≤ n it
  is enough to put n in the set, and the tree that asks everything does that.

  The sensitivity is at most n for an easier reason: there are only n bits to
  flip.

  Useful facts:
  - `Nat.sInf_le : m ∈ s → sInf s ≤ m`
  - `fullTree_computes f`, `fullTree_depth f is a`   from the last mission
  - `Finset.card_le_univ s : s.card ≤ Fintype.card α`
  - `Fintype.card_fin n : Fintype.card (Fin n) = n`

  The lecture leaves both of these as bonus problems, with no solution posted.

  TODO: prove both bounds.
-/

open Berkeley

variable {n : ℕ}

theorem DecisionTreeTrivialUpperBound (f : BoolFn n) :
    DecisionTreeComplexity f ≤ n := by
  apply Nat.sInf_le
  refine ⟨fullTree f (List.finRange n) (fun _ => false), fullTree_computes f, ?_⟩
  simp [fullTree_depth]

theorem SensitivityTrivialUpperBound (f : BoolFn n) :
    sensitivity f ≤ n := by
  unfold sensitivity
  apply Finset.sup_le
  intro x _
  calc sensitivityAt f x
    _ ≤ Fintype.card (Fin n) := by
        exact Finset.card_le_univ _
    _ = n := by
        exact Fintype.card_fin n
