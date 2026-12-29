-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Something is wrong here

  You send a word c of the code. Noise changes a few symbols and r arrives. If
  r is not in the code, the receiver knows that something went wrong.

      c ●╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌● nearest other word
        └── fewer than d ──┘
             r cannot reach

  Words of the code are at least d apart. So between 1 and d - 1 errors can
  never turn one into another, and the damage is always noticed.

  Useful facts:
  - `hammingDist_self x : hammingDist x x = 0`
  - `rw [h] at h'` rewrites inside a hypothesis

  TODO: assume `r ∈ C`, and find the contradiction.
-/

namespace Berkeley

variable {α : Type*} [DecidableEq α] {n : ℕ}

theorem detects_dMinus1_errors (C : Code n α) (d : ℕ) (hd : 1 ≤ d)
    (h_minDist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → hammingDist u v ≥ d)
    (c r : Codeword n α) (hc : c ∈ C)
    (h_errors : 1 ≤ hammingDist c r) (h_few : hammingDist c r ≤ d - 1) :
    r ∉ C := by
  intro hr
  have hne : c ≠ r := by
    intro h
    rw [h, hammingDist_self] at h_errors
    omega
  have h_far := h_minDist c hc r hr hne
  omega

end Berkeley
