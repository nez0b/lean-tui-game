-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Voyage.Berkeley.Rsa

/- # Back to where you started

  Now a program of a different kind: a cipher. RSA works because some powers
  bring you back. Fermat's little theorem says, for a prime p, that x ^ p = x
  modulo p. So every further p - 1 steps in the exponent change nothing:

      x ^ 1  =  x ^ (1 + (p - 1))  =  x ^ (1 + 2(p - 1))  =  ...  =  x

  `ZMod p` is the type of numbers modulo p. `[Fact p.Prime]` hands Lean the
  proof that p is prime, wherever it is needed.

  You may know the form x ^ (p - 1) = 1. It fails for x = 0. Starting from
  x ^ p = x and using induction on c avoids that special case.

  Useful facts:
  - `ZMod.pow_card x : x ^ p = x`
  - `pow_add a m n : a ^ (m + n) = a ^ m * a ^ n`
  - `pow_succ a n : a ^ (n + 1) = a ^ n * a`

  TODO: prove the step.
-/

namespace Berkeley

theorem rsa_core (p : ℕ) [hp : Fact p.Prime] (c : ℕ) (x : ZMod p) :
    x ^ (1 + c * (p - 1)) = x := by
  induction c with
  | zero => simp
  | succ c ih =>
    have heq : 1 + (c + 1) * (p - 1) = 1 + c * (p - 1) + (p - 1) := by ring
    have hp1 : p - 1 + 1 = p := by
      have := hp.out.two_le
      omega
    rw [heq, pow_add, ih, mul_comm, ← pow_succ, hp1]
    exact ZMod.pow_card x

end Berkeley
