-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 7. MIT.
import Lec7.both_primes
import Lec7.glue_the_halves

/- # The message comes back

      structure PublicKey where n, e : ℕ
      structure SecretKey where
        pub : PublicKey
        p q d k : ℕ
        hp : p.Prime      hq : q.Prime      hpq_neq : p ≠ q
        hn   : pub.n = p * q
        h_ed : pub.e * d = 1 + k * (p - 1) * (q - 1)

      encrypt pub m := (m : ZMod pub.n) ^ pub.e
      decrypt sec c := c ^ sec.d

  Decrypting an encrypted message gives the message, modulo n. So the message
  itself comes back if it is smaller than n.

  This proves that RSA is correct. It does not prove that it is safe. That
  would mean showing that nobody can compute d from the public key, and no one
  knows how. Real systems also pad the message first: without that, the same
  message always gives the same ciphertext.

  Useful facts:
  - `rsa_zmod_p`, `rsa_zmod_q` : the claim modulo p and modulo q
  - `rsa_crt_pow hpq hp hq` : the claim modulo p * q
  - `Nat.Prime.eq_one_or_self_of_dvd : q.Prime → ∀ p, p ∣ q → p = 1 ∨ p = q`
  - `Nat.Prime.ne_one : p.Prime → p ≠ 1`
  - `push_cast at h` moves casts inward

  TODO: collect the two halves, show that p and q are coprime, and glue.
-/

namespace Berkeley

theorem rsa_correctness (sec : SecretKey) (m : ℕ) :
    decrypt sec (encrypt sec.pub m) = (m : ZMod sec.pub.n) := by
  dsimp only [decrypt, encrypt]
  rw [← pow_mul, sec.hn]
  haveI : Fact sec.p.Prime := ⟨sec.hp⟩
  haveI : Fact sec.q.Prime := ⟨sec.hq⟩
  have hpq_coprime : sec.p.Coprime sec.q := by
    apply (Nat.Prime.coprime_iff_not_dvd sec.hp).2
    intro h_dvd
    rcases sec.hq.eq_one_or_self_of_dvd sec.p h_dvd with h | h
    · exact sec.hp.ne_one h
    · exact sec.hpq_neq h
  have hp_eq := rsa_zmod_p (m := m) sec.h_ed
  have hq_eq := rsa_zmod_q (m := m) sec.h_ed
  push_cast at hp_eq hq_eq
  exact rsa_crt_pow hpq_coprime hp_eq hq_eq

end Berkeley
