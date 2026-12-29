-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Lec6.correct_errors

/- # The decoder is right

  The decoder returns a word of the code that is closest to r:

      noncomputable def decode (C) (r) : Option (Codeword n α) :=
        if h : C.Nonempty then
          some (C.exists_min_image (fun c => hammingDist c r) h).choose
        else none

  `exists_min_image` proves that a closest word exists. `.choose` picks one and
  `.choose_spec` is the proof that the choice is good:

      choose_spec.1 : it is in C
      choose_spec.2 : ∀ c' ∈ C, its distance to r is ≤ the distance of c'

  The price is `noncomputable`: this decoder can be reasoned about, not run.
  Its twin `decodeEval` runs on a list of words. If two words are equally
  close, it keeps the first.

  The lecture proves the first theorem. The last one is the reason to have a
  decoder at all: with at most t errors, it returns the word that was sent.

  TODO: prove the two facts about `decode`, then combine them.
-/

namespace Berkeley

variable {α : Type*} [DecidableEq α] {n : ℕ}

#eval decodeEval [![false, false, false], ![true, true, true]] ![true, true, false]

theorem decode_mem (C : Code n α) (r : Codeword n α) (c : Codeword n α)
    (h : decode C r = some c) : c ∈ C := by
  simp only [decode] at h
  split_ifs at h with hne
  have heq := Option.some.inj h
  rw [← heq]
  exact (C.exists_min_image (fun c => hammingDist c r) hne).choose_spec.1

theorem decode_closest (C : Code n α) (r c : Codeword n α)
    (h : decode C r = some c) : ∀ c' ∈ C, hammingDist c r ≤ hammingDist c' r := by
  simp only [decode] at h
  split_ifs at h with hne
  have heq := Option.some.inj h
  rw [← heq]
  exact (C.exists_min_image (fun c => hammingDist c r) hne).choose_spec.2

theorem decode_recovers (C : Code n α) (t : ℕ)
    (h_dist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → 2 * t + 1 ≤ hammingDist u v)
    (c r c' : Codeword n α) (hc : c ∈ C) (h_errors : hammingDist c r ≤ t)
    (h : decode C r = some c') : c' = c := by
  by_contra hne
  have h_far := error_correction C t h_dist c r hc h_errors c' (decode_mem C r c' h) hne
  have h_near := decode_closest C r c' h c hc
  omega

end Berkeley
