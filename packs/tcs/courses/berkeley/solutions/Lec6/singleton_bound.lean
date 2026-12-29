-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Lec6.cut_the_tail

/- # The Singleton bound

  Cut every word of the code down to its first n - d + 1 symbols. By the last
  mission no two words become equal. So the code is no bigger than the set of
  all words of that length:

      M  ≤  q ^ (n - d + 1)

  The bound is named after Richard Singleton. It has nothing to do with sets
  that have one element.

  Codes that reach it are called MDS codes. The repetition code is one: d = n
  gives M ≤ q ^ 1, and it has one word per symbol. Reed-Solomon codes, which
  protect QR codes and compact discs, are the famous ones.

  Useful facts:
  - `Set.InjOn f C` : for u, v in C, `f u = f v → u = v`
  - `Finset.card_le_card_of_injOn f (maps into t) (injective on s) :
       s.card ≤ t.card`

  TODO: prove that the cut is injective on C, then compare sizes.
-/

namespace Berkeley

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

theorem singleton_bound (C : Code n α) (d : ℕ)
    (hd : 1 ≤ d) (hdn : d ≤ n)
    (h_minDist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → hammingDist u v ≥ d) :
    C.card ≤ (Fintype.card α) ^ (n - d + 1) := by
  let f : Codeword n α → Codeword (n - d + 1) α := project (n - d + 1) (by omega)
  have h_inj : Set.InjOn f C := by
    intro u hu v hv h_feq
    by_contra h_neq
    exact project_ne_of_large_dist d hd hdn u v (h_minDist u hu v hv h_neq) h_neq h_feq
  calc C.card
      ≤ (Finset.univ : Finset (Codeword (n - d + 1) α)).card := by
        exact Finset.card_le_card_of_injOn f (fun _ _ => Finset.mem_univ _) h_inj
    _ = (Fintype.card α) ^ (n - d + 1) := by
        rw [Finset.card_univ]
        simp [Codeword]

end Berkeley
