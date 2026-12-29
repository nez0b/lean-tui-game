-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Voyage.Berkeley.DecisionTree

/- # Ask about everything

  Every function on n bits has a decision tree: ask for all the bits, one after
  the other, then look up the answer.

      def fullTree (f) : List (Fin n) → BoolInput n → DecisionTree n
        | [],      a => .leaf (f a)
        | i :: is, a => .node i (fullTree f is (Function.update a i false))
                                (fullTree f is (Function.update a i true))

  The list `is` holds the questions still to ask. The input `a` is a notebook:
  `Function.update a i b` is `a` with entry i overwritten by b.

  On input x, bits in the list are read from x and the others from the
  notebook. If the list contains every position, all of x has been read.

  `List.finRange n` is the list of all elements of `Fin n`.

  TODO: compute the depth, finish the evaluation step, and conclude that the
  tree computes f. The bookkeeping about the notebook, `key`, is done.
-/

open Berkeley

variable {n : ℕ}

theorem fullTree_depth (f : BoolFn n) (is : List (Fin n)) (a : BoolInput n) :
    (fullTree f is a).depth = is.length := by
  induction is generalizing a with
  | nil => rfl
  | cons i is ih =>
    simp [fullTree, DecisionTree.depth, ih, Nat.add_comm]

theorem fullTree_eval (f : BoolFn n) (is : List (Fin n)) (a x : BoolInput n) :
    (fullTree f is a).eval x = f (fun j => if j ∈ is then x j else a j) := by
  induction is generalizing a with
  | nil => simp [fullTree, DecisionTree.eval]
  | cons i is ih =>
    have key : ∀ b, x i = b →
        (fun j => if j ∈ is then x j else Function.update a i b j) =
        (fun j => if j ∈ i :: is then x j else a j) := by
      intro b hb
      funext j
      by_cases hj : j = i
      · subst hj; simp [hb]
      · simp [hj]
    cases hx : x i with
    | false =>
      simp only [fullTree, DecisionTree.eval, hx, ih, key false hx]
      rfl
    | true =>
      simp only [fullTree, DecisionTree.eval, hx, ih, key true hx]
      rfl

theorem fullTree_computes (f : BoolFn n) :
    (fullTree f (List.finRange n) (fun _ => false)).computes f := by
  intro x
  simp [fullTree_eval]
