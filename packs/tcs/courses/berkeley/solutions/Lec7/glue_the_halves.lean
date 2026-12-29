-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Voyage.Berkeley.Rsa

/- # Glue the halves

  You know something modulo p and modulo q, and you want it modulo p * q. The
  Chinese remainder theorem says that if p and q have no common factor, then a
  number modulo p * q is the same as a pair:

      ZMod (p * q)   ≃   ZMod p × ZMod q
           x         ↦   (x mod p, x mod q)

      p = 3, q = 5:     8 ↦ (2, 3)     and no other number below 15 does

  So two numbers with equal halves are equal.

  Useful facts:
  - `ZMod.chineseRemainder hpq` is that map, `.injective` its injectivity
  - `map_natCast` : such a map sends the number n to the number n
  - `ext` splits an equality of pairs in two
  - `tac <;> assumption` closes every goal left by `tac` with a hypothesis

  TODO: prove the first form. The second says the same with the cast inside.
-/

namespace Berkeley

theorem rsa_crt {p q m ed : ℕ} (hpq : p.Coprime q)
    (hp : ((m ^ ed : ℕ) : ZMod p) = (m : ZMod p))
    (hq : ((m ^ ed : ℕ) : ZMod q) = (m : ZMod q)) :
    ((m ^ ed : ℕ) : ZMod (p * q)) = (m : ZMod (p * q)) := by
  apply (ZMod.chineseRemainder hpq).injective
  simp only [map_natCast]
  ext <;> assumption

theorem rsa_crt_pow {p q m ed : ℕ} (hpq : p.Coprime q)
    (hp : ((m : ZMod p) ^ ed) = (m : ZMod p))
    (hq : ((m : ZMod q) ^ ed) = (m : ZMod q)) :
    ((m : ZMod (p * q)) ^ ed) = (m : ZMod (p * q)) := by
  have hp' : ((m ^ ed : ℕ) : ZMod p) = (m : ZMod p) := by
    rw [Nat.cast_pow]
    exact hp
  have hq' : ((m ^ ed : ℕ) : ZMod q) = (m : ZMod q) := by
    rw [Nat.cast_pow]
    exact hq
  have h' := rsa_crt hpq hp' hq'
  rw [Nat.cast_pow] at h'
  exact h'

end Berkeley
