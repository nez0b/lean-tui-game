-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Mathlib.Tactic

/- # Show your working

  A `calc` block is a chain of steps, each with a reason, laid out the way you
  would on paper. The `_` stands for the right side of the line above.

      calc
        a ≤ b := h1
        _ = c := h2
        _ < d := h3        the whole chain proves a < d

  Lean combines `≤`, `=` and `<` for you.

  The trick in the next two is the first line. It rewrites the left side so
  that the quantities you know about appear in it.

  TODO: supply the reasons.
-/

theorem chain (a b c d : ℕ) (h1 : a ≤ b) (h2 : b = c) (h3 : c < d) : a < d :=
  calc
    a ≤ b := h1
    _ = c := h2
    _ < d := h3

theorem square_of_sum {a b : ℚ} (h1 : a - b = 4) (h2 : a * b = 1) :
    (a + b) ^ 2 = 20 :=
  calc
    (a + b) ^ 2 = (a - b) ^ 2 + 4 * (a * b) := by ring
    _ = 4 ^ 2 + 4 * 1 := by rw [h1, h2]
    _ = 20 := by ring

theorem solve_for_r {r s : ℝ} (h1 : s = 3) (h2 : r + 2 * s = -1) : r = -7 :=
  calc
    r = r + 2 * s - 2 * s := by ring
    _ = -1 - 2 * s := by rw [h2]
    _ = -1 - 2 * 3 := by rw [h1]
    _ = -7 := by ring
