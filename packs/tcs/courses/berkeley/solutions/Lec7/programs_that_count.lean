-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Voyage.Berkeley.TimeM

/- # Programs that count

  How do you prove that a program is fast? First make it count. `TimeM ℕ α` is
  a result together with a cost:

      structure TimeM (T α) where
        ret  : α          ⟪m⟫ is short for m.ret
        time : T

  In a `do` block, costs add up behind the scenes. A `✓` spends one unit.

      def max2 (x y : ℕ) : TimeM ℕ ℕ := do
        ✓                         one comparison
        if x ≤ y then return y
        else return x

  Lean does not check that you ticked honestly. A program with no ticks has
  cost 0, whatever it does. You choose what to count, here comparisons, and
  must put a `✓` in front of each one.

  Useful fact:
  - `le_of_not_ge : ¬ a ≤ b → b ≤ a`

  TODO: prove that `max2` is right, and that it costs exactly 1.
-/

namespace Berkeley.TimeM

#eval max2 4 2

theorem max2_correct (x y : ℕ) : ⟪max2 x y⟫ = max x y := by
  by_cases h : x ≤ y
  · simp [max2, h]
  · simp [max2, h, le_of_not_ge h]

theorem max2_time (x y : ℕ) : (max2 x y).time = 1 := by
  by_cases h : x ≤ y
  · simp [max2, h]
  · simp [max2, h]

end Berkeley.TimeM
