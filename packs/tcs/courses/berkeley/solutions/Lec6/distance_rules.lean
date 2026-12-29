-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Distance behaves like distance

  A word of length n is a function from positions to symbols. The Hamming
  distance of two words is the number of positions where they differ.

      u = 0 1 0 1 0 1
      v = 0 0 1 1 1 1
            ^ ^   ^          distance 3

      hammingDist' u v := (Finset.univ.filter (fun i => u i ≠ v i)).card

  Two rules make it a distance. It is symmetric, and a detour is never shorter:
  d(u, w) ≤ d(u, v) + d(v, w). If u and w differ at position i, then v cannot
  agree with both of them there, so i is counted on the right as well.

  Useful facts:
  - `ne_comm : a ≠ b ↔ b ≠ a`
  - `Finset.card_le_card : s ⊆ t → s.card ≤ t.card`
  - `Finset.card_union_le s t : (s ∪ t).card ≤ s.card + t.card`
  - `congr 1` reduces "these sizes are equal" to "these sets are equal"

  TODO: prove both rules.
-/

namespace Berkeley

variable {α : Type*} [DecidableEq α] {n : ℕ}

theorem hammingDist'_comm (u v : Codeword n α) :
    hammingDist' u v = hammingDist' v u := by
  unfold hammingDist'
  congr 1
  ext i
  simp [ne_comm]

theorem hammingDist'_triangle (u v w : Codeword n α) :
    hammingDist' u w ≤ hammingDist' u v + hammingDist' v w := by
  unfold hammingDist'
  have hsub : (Finset.univ.filter (fun i => u i ≠ w i)) ⊆
      (Finset.univ.filter (fun i => u i ≠ v i)) ∪
      (Finset.univ.filter (fun i => v i ≠ w i)) := by
    intro i hi
    simp only [Finset.mem_union, Finset.mem_filter, Finset.mem_univ, true_and] at hi ⊢
    by_contra hno
    push_neg at hno
    exact hi (hno.1.trans hno.2)
  exact (Finset.card_le_card hsub).trans (Finset.card_union_le _ _)

end Berkeley
