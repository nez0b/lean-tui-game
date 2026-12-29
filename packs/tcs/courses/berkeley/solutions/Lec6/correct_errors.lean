-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Only one word is close

  Noticing an error is good. Undoing it is better. If at most t symbols were
  changed, and the words of the code are at least 2t + 1 apart, then the word
  that was sent is the only one within distance t of what arrived.

      c ───≤ t───▶ r ─────> t─────▶ c'
      └────────── ≥ 2t + 1 ─────────┘

  So the receiver can take the nearest word and be right. A code with minimum
  distance d corrects t errors as long as 2t + 1 ≤ d, but detects d - 1.

  Useful facts:
  - `hammingDist_triangle x y z :
       hammingDist x z ≤ hammingDist x y + hammingDist y z`
  - `hammingDist_comm x y : hammingDist x y = hammingDist y x`

  TODO: show that every other word of the code is too far away.
-/

namespace Berkeley

variable {α : Type*} [DecidableEq α] {n : ℕ}

theorem error_correction (C : Code n α) (t : ℕ)
    (h_dist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → 2 * t + 1 ≤ hammingDist u v)
    (c r : Codeword n α) (hc : c ∈ C)
    (h_errors : hammingDist c r ≤ t) :
    ∀ c' ∈ C, c' ≠ c → hammingDist c' r > t := by
  intro c' hc' hne
  have h_tri := hammingDist_triangle c r c'
  have h_ge := h_dist c hc c' hc' (Ne.symm hne)
  have h_sym := hammingDist_comm r c'
  omega

end Berkeley
