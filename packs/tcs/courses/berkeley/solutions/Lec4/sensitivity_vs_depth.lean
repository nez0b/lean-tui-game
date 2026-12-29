-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Lec4.path_within_depth
import Lec4.sensitivity_on_a_path

/- # Sensitivity against depth

  Now put the two halves together, for one fixed tree:

      sensitivityAt f x   ≤   pathLength t x   ≤   t.depth
           every sensitive            no path beats
           bit gets asked             the depth

  This holds at each x, so it holds at the worst x. In Lean the worst x is a
  supremum over a finite set:

      sensitivity f = Finset.univ.sup (fun x => sensitivityAt f x)

  Useful facts:
  - `Finset.sup_le : (∀ b ∈ s, f b ≤ a) → s.sup f ≤ a`
  - `sensitivityAt_le_pathLength h_comp x : sensitivityAt f x ≤ pathLength t x`
  - `pathLength_le_depth t x : pathLength t x ≤ t.depth`

  TODO: reduce to a single input, then chain the two bounds.
-/

open Berkeley

variable {n : ℕ}

theorem sensitivityLeDecisionTreeComplexity {t : DecisionTree n} {f : BoolFn n}
    (h_comp : t.computes f) : sensitivity f ≤ t.depth := by
  unfold sensitivity
  apply Finset.sup_le
  intro x _
  calc sensitivityAt f x
    _ ≤ pathLength t x := sensitivityAt_le_pathLength h_comp x
    _ ≤ t.depth        := pathLength_le_depth t x
