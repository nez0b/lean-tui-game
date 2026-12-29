-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Voyage.Berkeley.Warmup

/- # Through the looking glass

  `mirror` swaps left and right at every node, all the way down:

          2                     2
         / \                   / \
        1   6      mirror     6   1
           / \    ───────▶   / \
          5   9             9   5

  Do it twice and you are back where you started.

  Induction works on any inductive type, not just numbers. A tree is either
  `empty` or a `node n l r`, so there are two cases. In the `node` case you may
  assume the claim for both subtrees:

      ih_l : mirror (mirror l) = l
      ih_r : mirror (mirror r) = r

  The shape to write:

      induction t with
      | empty => ...
      | node n l r ih_l ih_r => ...

  `dsimp [mirror]` unfolds the definition by one step on each side.

  TODO: prove it.
-/

open Berkeley

theorem mirror_mirror (t : BinTree) : mirror (mirror t) = t := by
  induction t with
  | empty =>
    rfl
  | node n l r ih_l ih_r =>
    dsimp [mirror]
    rw [ih_l, ih_r]
