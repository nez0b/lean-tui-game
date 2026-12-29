-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Voyage.Berkeley.DecisionTree

/- # Plant a tree

  A decision tree computes a function by asking for one bit at a time.

      inductive DecisionTree (n : ℕ) where
        | leaf (val : Bool)
        | node (i : Fin n) (left right : DecisionTree n)

  At `node i l r` it looks at bit i, then goes left on 0 and right on 1. At a
  leaf it answers. Here is AND on two bits:

              x₀?
            0/   \1
            0     x₁?
                0/   \1
                0     1

  It stops early when x₀ = 0. The depth is the number of questions on the worst
  input, here 2. Leaves cost nothing.

  TODO: plant trees for the parity of two bits and the majority of three. The
  checks run them on every input and measure the depth.
-/

open Berkeley

def AND2 : DecisionTree 2 :=
  .node 0
    (.leaf false)
    (.node 1 (.leaf false) (.leaf true))

def PARITY2 : DecisionTree 2 :=
  .node 0
    (.node 1 (.leaf false) (.leaf true))
    (.node 1 (.leaf true) (.leaf false))

def MAJ3 : DecisionTree 3 :=
  .node 0
    (.node 1 (.leaf false) (.node 2 (.leaf false) (.leaf true)))
    (.node 1 (.node 2 (.leaf false) (.leaf true)) (.leaf true))
