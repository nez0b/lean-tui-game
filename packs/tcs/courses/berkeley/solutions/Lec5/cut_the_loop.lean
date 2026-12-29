-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Voyage.Berkeley.Graph

/- # Cut the loop

  A walk that visits a vertex twice contains a loop. Skip it, and you have a
  shorter walk between the same ends.

      a ──▶ x ──▶ b ──▶ c ──▶ x ──▶ d         visits x twice
      a ──▶ x ─────────────────────▶ d         two vertices fewer

  `p.dropTo x hx` is the part of p that starts at its first visit to x, where
  `hx : x ∈ p.toList` says that there is one.

  The hypothesis `h_drop` says that dropping never makes a walk longer. The
  lecture leaves that as homework, so here you may assume it. You will prove it
  in Problem Set 3, and then this theorem holds with no assumptions.

  A list with no repeats is called `Nodup`. If u :: rest has a repeat, then
  either u occurs in rest, or rest itself has a repeat.

  Useful facts:
  - `Nat.lt_succ_of_le : n ≤ m → n < succ m`
  - `Nat.succ_lt_succ : n < m → succ n < succ m`

  TODO: settle the two cases.
-/

universe u

namespace Berkeley.MyGraph.Walk

variable {V : Type u} [DecidableEq V] {G : MyGraph V}

theorem exists_shorter_walk_of_dropTo
    (h_drop : ∀ {u v : V} (p : Walk (G := G) u v) (x : V) (hx : x ∈ p.toList),
      (p.dropTo x hx).length ≤ p.length)
    {u v : V} (p : Walk (G := G) u v) :
    ¬ p.toList.Nodup → ∃ (p' : Walk (G := G) u v), p'.length < p.length := by
  induction p with
  | nil => intro h; simp [toList] at h
  | @cons u v w h_adj p_rest ih =>
    intro h_dup
    have hcases : u ∈ p_rest.toList ∨ ¬ p_rest.toList.Nodup := by
      by_contra hno
      push_neg at hno
      exact h_dup (List.nodup_cons.mpr hno)
    cases hcases with
    | inl h_again =>
      refine ⟨p_rest.dropTo u h_again, ?_⟩
      exact Nat.lt_succ_of_le (h_drop p_rest u h_again)
    | inr h_later =>
      obtain ⟨q, hq⟩ := ih h_later
      exact ⟨cons h_adj q, Nat.succ_lt_succ hq⟩

end Berkeley.MyGraph.Walk
