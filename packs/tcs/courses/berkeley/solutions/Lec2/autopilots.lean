-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 2. MIT.
import Mathlib.Tactic

/- # Three autopilots

      omega      linear facts about ℕ and ℤ. Knows that 3 - 5 = 0 in ℕ.
      linarith   linear inequalities over ordered fields such as ℚ and ℝ,
                 using the hypotheses you have
      ring       equations that hold in every commutative ring

  "Linear" means no variable times another variable. `ring` is the one that
  does products, but it only proves equations, and it never looks at your
  hypotheses.

  Look closely at the first claim. On `Nat`, `n - 5` is 0 whenever n < 5, so
  `(n - 5) + 5` is not always `n`. It is always at least `n`.

  TODO: one tactic each.
-/

theorem omega_ex (n : ℕ) : (n - 5) + 5 ≥ n := by
  omega

theorem linarith_ex (x y : ℚ) (h1 : 2 * x < y) (h2 : y < 10) : x < 5 := by
  linarith

theorem ring_ex (a b : ℤ) : (a + b) * (a - b) = a ^ 2 - b ^ 2 := by
  ring

/-- `omega` works on `ℤ` too, where subtraction is the real thing. -/
theorem omega_int_ex (z : ℤ) (h : 2 * z + 1 > 0) : z ≥ 0 := by
  omega
