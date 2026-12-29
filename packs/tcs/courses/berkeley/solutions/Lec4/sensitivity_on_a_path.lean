-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Lec4.one_question_one_flip

/- # Every sensitive bit gets asked

  If a tree computes f, then on input x it must ask for every bit that f is
  sensitive to at x. If it skipped one, it could not notice the flip, and it
  would give one answer to two inputs that need different answers.

      sensitivityAt f x  ≤  pathLength t x

  The proof is by induction on the tree, for all f at once (`generalizing f`),
  because each subtree computes a different function.

      node i l r:   say x i = 1, so the walk goes right
                    f agrees with r.eval on every y with y i = x i
                    sensitivity of f       ≤ 1 + sensitivity of r.eval
                    sensitivity of r.eval  ≤ pathLength r x          by ih_r

  From the mission before:
  - `sensitivityAt_step i x hfg : sensitivityAt f x ≤ 1 + sensitivityAt g x`
     where `hfg : ∀ y, y i = x i → f y = g y`

  Every tree computes its own `eval`, and `fun _ => rfl` proves it.

  TODO: the leaf is done. Finish the two node cases.
-/

open Berkeley

variable {n : ℕ}

theorem sensitivityAt_le_pathLength {t : DecisionTree n} {f : BoolFn n}
    (h_comp : t.computes f) (x : BoolInput n) :
    sensitivityAt f x ≤ pathLength t x := by
  induction t generalizing f with
  | leaf val =>
    unfold pathLength sensitivityAt
    unfold DecisionTree.computes DecisionTree.eval at h_comp
    simp [h_comp]
  | node i l r ih_l ih_r =>
    unfold pathLength
    by_cases hxi : x i = true
    · have hfg : ∀ y, y i = x i → f y = r.eval y := by
        intro y hy
        simp [h_comp y, DecisionTree.eval, hy, hxi]
      have ih := ih_r (f := r.eval) (fun _ => rfl)
      have step := sensitivityAt_step i x hfg
      simp [hxi]
      omega
    · have hfg : ∀ y, y i = x i → f y = l.eval y := by
        intro y hy
        simp [h_comp y, DecisionTree.eval, hy, hxi]
      have ih := ih_l (f := l.eval) (fun _ => rfl)
      have step := sensitivityAt_step i x hfg
      simp [hxi]
      omega
