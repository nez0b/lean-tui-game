-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Voyage.Berkeley.Trees

/- # One more leaf than nodes

  In a full binary tree every node has exactly two children. Draw a few:

        ●           ●              ●
                   / \            / \
                  ●   ●          ●   ●
                                    / \
                                   ●   ●

      1 leaf      2 leaves       3 leaves
      0 nodes     1 node         2 nodes

  There is always one more leaf than there are internal nodes. The definitions:

      leaves leaf           = 1          internals leaf           = 0
      leaves (node t₁ t₂)   = leaves t₁ + leaves t₂
      internals (node t₁ t₂) = internals t₁ + internals t₂ + 1

  In the node case, the two subtrees each bring one spare leaf. One of them
  pays for the new node. The other is the spare of the whole tree.

  TODO: prove it by induction on the tree.
-/

open Berkeley myTree

theorem leaves_eq_internals_add_one (t : myTree) :
    leaves t = internals t + 1 := by
  induction t with
  | leaf =>
    simp [leaves, internals]
  | node t1 t2 ih1 ih2 =>
    simp [leaves, internals, ih1, ih2]
    ring
