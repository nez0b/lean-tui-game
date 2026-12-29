-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Voyage.Berkeley.NaeColoring

/- # Small enough to check

  Next you will turn clauses into a graph, and three colours will stand for
  ground (0), true (1) and false (2). Each clause becomes a triangle, and each
  corner hangs on one variable:

                 ground
               /    │    \
             x0     x1     x2          a variable is 1 or 2, never 0
             │      │      │
             n0 ─── n1 ─── n2          the three corners all differ,
             └─────────────┘           and each differs from its variable

  `clauseNodeColor a b c k` is the colour of corner k when the variables have
  the values a, b, c. Does this table work? There are 8 rows and 9 pairs of
  corners. The computer can look at all of them.

  `decide` proves a statement by computing its truth value. It needs a closed
  statement, about finite types, that is small enough to run.

  TODO: the four facts below carry the whole reduction. Have them checked.
-/

namespace Berkeley

theorem corners_differ : ∀ a b c : Bool, ¬(a = b ∧ b = c) →
    ∀ i j : Fin 3, i ≠ j → clauseNodeColor a b c i ≠ clauseNodeColor a b c j := by
  decide

theorem corner_vs_variable : ∀ a b c : Bool,
    clauseNodeColor a b c 0 ≠ (if a then 1 else 2) ∧
    clauseNodeColor a b c 1 ≠ (if b then 1 else 2) ∧
    clauseNodeColor a b c 2 ≠ (if c then 1 else 2) := by
  decide

/-- Three different colours cannot all avoid a fourth one. -/
theorem no_room : ∀ x a b c : Fin 3,
    a ≠ b → a ≠ c → b ≠ c → a ≠ x → b ≠ x → ¬ c ≠ x := by
  decide

/-- Rule out two colours, and only one is left. -/
theorem one_colour_left : ∀ g x y : Fin 3,
    x ≠ g → x ≠ g + 1 → y ≠ g → y ≠ g + 1 → x = y := by
  decide

end Berkeley
