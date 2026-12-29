-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Cut the tail

  Keep only the first k symbols of each word:

      project k hk c := fun i => c (Fin.castLE hk i)

  `Fin.castLE hk` reads a position below k as a position below n.

  Take k = n - d + 1. If u and v agree there, they can only differ in the last
  d - 1 positions:

      u =  a b c d e │ x y          n = 7, d = 3, k = 5
      v =  a b c d e │ p q          distance at most 2, less than d
           └─ kept ─┘ └d-1┘

  So words at distance d or more stay different after the cut.

  `congr_fun h i` turns an equality of functions into an equality at i. The
  count of the last d - 1 positions is done for you.

  TODO: show that a difference must be in the tail, then conclude.
-/

namespace Berkeley

variable {α : Type*} [DecidableEq α] {n : ℕ}

theorem project_ne_of_large_dist (d : ℕ) (hd : 1 ≤ d) (hdn : d ≤ n)
    (u v : Codeword n α) (h_dist : hammingDist u v ≥ d) (h_neq : u ≠ v) :
    project (n - d + 1) (by omega) u ≠ project (n - d + 1) (by omega) v := by
  intro h_proj_eq
  have h_agree : ∀ i : Fin (n - d + 1),
      u (Fin.castLE (by omega) i) = v (Fin.castLE (by omega) i) := fun i =>
    congr_fun h_proj_eq i
  let high : Finset (Fin n) := Finset.univ.filter (fun i : Fin n => n - d + 1 ≤ i.val)
  have h_sub : (Finset.univ.filter (fun i : Fin n => u i ≠ v i)) ⊆ high := by
    intro ⟨i, hi⟩ hmem
    simp only [high, Finset.mem_filter, Finset.mem_univ, true_and] at hmem ⊢
    by_contra h_lt
    push_neg at h_lt
    exact hmem (h_agree ⟨i, by omega⟩)
  have h_high_card : high.card = d - 1 := by
    have key : high.card = (Finset.Ico (n - d + 1) n).card := by
      apply Finset.card_nbij (fun i => i.val)
      · intro ⟨i, hi⟩ hmem
        simp only [high, Finset.mem_coe, Finset.mem_filter, Finset.mem_univ, true_and] at hmem
        simp only [Finset.mem_coe, Finset.mem_Ico]
        exact ⟨hmem, hi⟩
      · intro a _ b _ h
        exact Fin.val_injective h
      · intro k hk
        simp only [Finset.mem_coe, Finset.mem_Ico] at hk
        simp only [high, Set.mem_image, Finset.mem_coe, Finset.mem_filter, Finset.mem_univ,
          true_and]
        exact ⟨⟨k, hk.2⟩, hk.1, rfl⟩
    rw [key, Nat.card_Ico]
    omega
  have h_dist_le : hammingDist u v ≤ d - 1 := by
    exact (Finset.card_le_card h_sub).trans h_high_card.le
  omega

end Berkeley
