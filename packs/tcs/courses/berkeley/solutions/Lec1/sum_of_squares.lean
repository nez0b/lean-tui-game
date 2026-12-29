-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 1. MIT.
import Voyage.Berkeley.Warmup

/- # The sum of squares

  With `square x = x * x` and `sumSeq f n = f 0 + f 1 + ... + f n`:

      0² + 1² + 2² + ... + n²  =  n (n + 1) (2n + 1) / 6

  We multiply by 6 instead of dividing. Division on `Nat` rounds down, and a
  claim with rounding in it is harder to work with.

  The induction step, on paper:

      6 (S(d) + (d+1)²)  =  6 S(d)  +  6 (d+1)²
                         =  d (d+1) (2d+1)  +  6 (d+1)²       by ih
                         =  (d+1) (d+2) (2d+3)                 algebra

  Tactics that help:
  - `simp [sumSeq, square]`  unfolds the two definitions
  - `ring_nf`                multiplies out and sorts both sides
  - `linarith`               proves linear facts from the hypotheses. It treats
                             d² and d³ as if they were plain variables.

  TODO: prove it by induction on `n`.
-/

open Berkeley

theorem sum_of_squares (n : Nat) :
    6 * sumSeq square n = n * (n + 1) * (2 * n + 1) := by
  induction n with
  | zero => rfl
  | succ d hd =>
    simp [sumSeq, square]
    ring_nf
    linarith
