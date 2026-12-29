-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Mathlib.Tactic
import Mathlib.Data.ZMod.Basic
import Mathlib.Data.Nat.Prime.Basic
import Mathlib.FieldTheory.Finite.Basic

/-! RSA keys, encryption and decryption: the definitions for the second half of Lecture 7. -/

namespace Berkeley

/-- What everybody may know: the modulus and the public exponent. -/
structure PublicKey where
  n : ℕ
  e : ℕ

/-- What only the owner knows, with the proofs that it fits the public key. -/
structure SecretKey where
  pub : PublicKey
  p   : ℕ
  q   : ℕ
  d   : ℕ
  k   : ℕ
  hp  : p.Prime
  hq  : q.Prime
  hpq_neq : p ≠ q
  hn  : pub.n = p * q
  h_ed : pub.e * d = 1 + k * (p - 1) * (q - 1)

/-- Raise the message to the public exponent. -/
def encrypt (pub : PublicKey) (m : ℕ) : ZMod pub.n :=
  (m : ZMod pub.n) ^ pub.e

/-- Raise the ciphertext to the secret exponent. -/
def decrypt (sec : SecretKey) (c : ZMod sec.pub.n) : ZMod sec.pub.n :=
  c ^ sec.d

end Berkeley
