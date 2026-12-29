-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Voyage.Berkeley.DecisionTree

/- # No path beats the depth

  Two ways to measure a tree:

      pathLength t x    questions asked on this input x
      t.depth           questions asked on the worst input

      pathLength (node i l r) x = 1 + if x i then pathLength r x
                                             else pathLength l x
      depth (node i l r)        = 1 + max (depth l) (depth r)

  A walk visits one of the two subtrees. The depth takes the larger of the two.
  So the walk can never be longer.

  `simp` knows that `a ≤ max b c` means `a ≤ b ∨ a ≤ c`.

  TODO: finish the two cases of the node step.
-/

open Berkeley

variable {n : ℕ}

theorem pathLength_le_depth (t : DecisionTree n) (x : BoolInput n) :
    pathLength t x ≤ t.depth := by
  induction t with
  | leaf _ => rfl
  | node i l r ih_l ih_r =>
    unfold pathLength DecisionTree.depth
    by_cases h : x i
    · simp [h]
      right
      exact ih_r
    · simp [h]
      left
      exact ih_l
