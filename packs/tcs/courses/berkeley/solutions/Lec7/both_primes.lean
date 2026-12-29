-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Lec7.fermat_engine

/- # One prime, then the other

  RSA picks two primes p and q, and two exponents e and d with

      e * d = 1 + k * (p - 1) * (q - 1)

  Encrypting raises m to the power e, decrypting raises the result to the power
  d. Together that is m ^ (e * d). Modulo p this is m again, by the last
  mission, since e * d has the form 1 + (something) * (p - 1). The same holds
  modulo q.

  The arrow in `((m ^ ed : ℕ) : ZMod p)` is a cast. It takes a natural number
  and reads it modulo p.

  Useful facts:
  - `Nat.cast_pow m n : ((m ^ n : ℕ) : ZMod p) = (m : ZMod p) ^ n`
  - `rsa_core p c x : x ^ (1 + c * (p - 1)) = x`
  - `ring` can reorder a product

  TODO: prove the general form, then use it for p and for q.
-/

namespace Berkeley

theorem rsa_zmod_of_factor (p : ℕ) [Fact p.Prime]
    (m ed c : ℕ) (h : ed = 1 + c * (p - 1)) :
    ((m ^ ed : ℕ) : ZMod p) = (m : ZMod p) := by
  rw [Nat.cast_pow, h]
  exact rsa_core p c (m : ZMod p)

theorem rsa_zmod_p {p q m e d k : ℕ} [Fact p.Prime]
    (h_ed : e * d = 1 + k * (p - 1) * (q - 1)) :
    ((m ^ (e * d) : ℕ) : ZMod p) = (m : ZMod p) := by
  have h' : e * d = 1 + (k * (q - 1)) * (p - 1) := by
    rw [h_ed]
    ring
  exact rsa_zmod_of_factor p m (e * d) (k * (q - 1)) h'

theorem rsa_zmod_q {p q m e d k : ℕ} [Fact q.Prime]
    (h_ed : e * d = 1 + k * (p - 1) * (q - 1)) :
    ((m ^ (e * d) : ℕ) : ZMod q) = (m : ZMod q) := by
  exact rsa_zmod_of_factor q m (e * d) (k * (p - 1)) h_ed

end Berkeley
