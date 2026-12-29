-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Say it n times

  The simplest code sends one bit n times:

      repetitionCode n = { 00...0 , 11...1 }

  The minimum distance of a code is the smallest distance between two different
  words in it. The definition has two halves: some pair is at distance d, and no
  pair is closer.

      hasMinDist C d  :=  (∃ u ∈ C, ∃ v ∈ C, u ≠ v ∧ hammingDist u v = d) ∧
                          (∀ u ∈ C, ∀ v ∈ C, u ≠ v → hammingDist u v ≥ d)

  From here on we use Mathlib's `hammingDist`, which counts the same positions.

  To see that the two words are different, look at one position. That needs a
  position, so n must not be 0.

  Useful facts:
  - `congr_fun : f = g → ∀ i, f i = g i`
  - `h.ge` turns `h : a = b` into `a ≥ b`
  - `absurd : P → ¬P → anything`

  TODO: compute the two distances, then prove both halves.
-/

namespace Berkeley

theorem repetitionCode_minDist (n : ℕ) (hn : n ≥ 2) :
    hasMinDist (repetitionCode n) n := by
  have h01 : hammingDist (fun _ : Fin n => false) (fun _ => true) = n := by
    simp [hammingDist]
  have h10 : hammingDist (fun _ : Fin n => true) (fun _ => false) = n := by
    simp [hammingDist]
  constructor
  · refine ⟨fun _ => false, by simp [repetitionCode], fun _ => true, by simp [repetitionCode], ?_, h01⟩
    intro h_eq
    have := congr_fun h_eq ⟨0, by omega⟩
    simp at this
  · intro u hu v hv huv
    simp only [repetitionCode, Finset.mem_insert, Finset.mem_singleton] at hu hv
    rcases hu with rfl | rfl <;> rcases hv with rfl | rfl
    · exact absurd rfl huv
    · exact h01.ge
    · exact h10.ge
    · exact absurd rfl huv

end Berkeley
