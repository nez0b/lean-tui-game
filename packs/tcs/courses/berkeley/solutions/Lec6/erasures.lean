-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Lost, not wrong

  An erasure is a symbol that is lost, and you know where. That is easier than
  an error, which gives no sign of its position.

      sent       1 1 0 1 0 0 1
      received   1 ? 0 1 ? 0 1        `none` marks a lost position

      consistent c e  :=  ∀ i, e i = none ∨ e i = some (c i)
      numErasures e   :=  the number of i with e i = none

  A code with minimum distance d survives d - 1 erasures. Two words that both
  fit what is left can differ only at lost positions, and those are too few.

  Compare: the same code corrects t errors when 2t + 1 ≤ d. So for d = 3 it is
  2 erasures against 1 error, and for d = 4 it is 3 against 1.

  Useful facts:
  - `Option.some.inj : some a = some b → a = b`
  - `hammingDist_pos : 0 < hammingDist x y ↔ x ≠ y`
  - `h.symm.trans h'` chains `h : a = b` and `h' : a = c` into `b = c`

  TODO: fill in the four cases, then finish with `omega`.
-/

namespace Berkeley

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

theorem erasure_correction (C : Code n α) (d : ℕ)
    (h_dist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → d ≤ hammingDist u v)
    (c : Codeword n α) (hc : c ∈ C)
    (e : ErasedWord n α) (h_cons : consistent c e)
    (h_era : numErasures e ≤ d - 1) :
    ∀ c' ∈ C, consistent c' e → c' = c := by
  intro c' hc' hcons'
  by_contra hne
  have h_sub : hammingDist c c' ≤ numErasures e := by
    apply Finset.card_le_card
    intro i hi
    simp only [Finset.mem_filter, Finset.mem_univ, true_and] at hi ⊢
    rcases h_cons i with h | h <;> rcases hcons' i with h' | h'
    · exact h
    · exact h
    · rw [h] at h'
      exact absurd h' (by simp)
    · exact absurd (Option.some.inj (h.symm.trans h')) hi
  have h_ge := h_dist c hc c' hc' (Ne.symm hne)
  have h_pos := hammingDist_pos.mpr (Ne.symm hne)
  omega

end Berkeley
