-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Lec6.balls_apart
import Lec6.shell_and_ball

/- # The Hamming bound

  How many words can a code have if it corrects t errors? Each word owns a ball
  of radius t, the balls are disjoint, and they all have to fit into the space
  of q ^ n words.

      M balls, each of volume V(n, t, q)      M · V(n, t, q) ≤ q ^ n

  A code that fills the space completely is called perfect. The [7,4,3] Hamming
  code is one: 16 words, balls of size 1 + 7 = 8, and 16 · 8 = 128 = 2 ^ 7.
  It is not the only kind. The repetition code of length 5 with t = 2 has
  2 · (1 + 5 + 10) = 32 = 2 ^ 5, and every odd length works in the same way.

  Useful facts:
  - `hammingBall_card c t : (hammingBall c t).card = ballVol n t (Fintype.card α)`
  - `Finset.card_biUnion` : the size of a union of disjoint sets is the sum of
    their sizes. It asks for the disjointness, which is `h_disj`.
  - `Finset.card_le_card (Finset.subset_univ _)`
  - `Finset.card_univ : Finset.univ.card = Fintype.card α`

  TODO: justify the five steps.
-/

namespace Berkeley

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

theorem hamming_bound (C : Code n α) (t : ℕ)
    (h_dist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → 2 * t + 1 ≤ hammingDist u v) :
    C.card * ballVol n t (Fintype.card α) ≤ (Fintype.card α) ^ n := by
  have h_disj : ∀ u ∈ C, ∀ v ∈ C, u ≠ v →
      Disjoint (hammingBall u t) (hammingBall v t) :=
    hammingBalls_disjoint C t h_dist
  calc C.card * ballVol n t (Fintype.card α)
      = ∑ _c ∈ C, ballVol n t (Fintype.card α) := by
          simp [Finset.sum_const, smul_eq_mul]
    _ = ∑ c ∈ C, (hammingBall c t).card := by
          apply Finset.sum_congr rfl
          intro c _
          exact (hammingBall_card c t).symm
    _ = (C.biUnion (fun c => hammingBall c t)).card := by
          rw [Finset.card_biUnion]
          intro a ha b hb hab
          exact h_disj a ha b hb hab
    _ ≤ (Finset.univ : Finset (Codeword n α)).card := by
          exact Finset.card_le_card (Finset.subset_univ _)
    _ = (Fintype.card α) ^ n := by
          rw [Finset.card_univ]
          simp [Codeword]

end Berkeley
