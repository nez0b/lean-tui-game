-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 6. MIT.
import Voyage.Berkeley.Codes

/- # Balls that do not touch

  The ball of radius t around u holds every word that u can become with at most
  t errors:

      hammingBall u t := Finset.univ.filter (fun v => hammingDist u v ≤ t)

  If the words of a code are at least 2t + 1 apart, their balls are disjoint.

         ╭─────────╮       ╭─────────╮
         │  u──t──▶│ · · · │◀──t──v  │
         ╰─────────╯       ╰─────────╯
            └──── at least 2t + 1 ────┘

  A word w in both balls would give a route from u to v of length at most 2t.

  Useful facts:
  - `hammingDist_triangle x y z :
       hammingDist x z ≤ hammingDist x y + hammingDist y z`
  - `hammingDist_comm x y : hammingDist x y = hammingDist y x`
  - `Finset.disjoint_left : Disjoint s t ↔ ∀ a, a ∈ s → a ∉ t`

  TODO: `w` is in both balls. Finish the argument.
-/

namespace Berkeley

variable {α : Type*} [Fintype α] [DecidableEq α] {n : ℕ}

theorem hammingBalls_disjoint (C : Code n α) (t : ℕ)
    (h_dist : ∀ u ∈ C, ∀ v ∈ C, u ≠ v → 2 * t + 1 ≤ hammingDist u v) :
    ∀ u ∈ C, ∀ v ∈ C, u ≠ v → Disjoint (hammingBall u t) (hammingBall v t) := by
  intro u hu v hv huv
  rw [Finset.disjoint_left]
  intro w hwu hwv
  simp only [hammingBall, Finset.mem_filter, Finset.mem_univ, true_and] at hwu hwv
  have h_tri := hammingDist_triangle u w v
  have h_ge := h_dist u hu v hv huv
  rw [hammingDist_comm] at hwv
  omega

end Berkeley
