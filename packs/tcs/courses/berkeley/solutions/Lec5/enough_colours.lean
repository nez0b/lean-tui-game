-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Lec5.recolour_one_vertex

/- # D + 1 colours are enough

  If every vertex has at most D neighbours, the graph can be properly coloured
  with D + 1 colours. This is the greedy algorithm: go through the vertices in
  any order and give each a colour its neighbours do not have.

      ∅   ⊆   {a}   ⊆   {a, b}   ⊆   {a, b, c}   ⊆   ...
          each step colours one more vertex, by extend_proper

  In Lean, the loop over vertices is an induction on a finite set:

      induction S using Finset.induction_on with
      | empty           => the claim for ∅
      | @insert a s ha ih => ha : a ∉ s, and ih is the claim for s

  A warning about names. The course notes call this Brooks' theorem. It is the
  easy bound that Brooks' theorem improves on. Brooks showed that D colours are
  enough for a connected graph, unless it is complete or an odd cycle.

  Useful facts:
  - `Finset.erase_insert : a ∉ s → (insert a s).erase a = s`
  - `Finset.mem_insert_self a s : a ∈ insert a s`
  - `extend_proper D S v hv hdeg c hc`      from the last mission

  TODO: prove both cases.
-/

universe u

namespace Berkeley.MyGraph

variable {V : Type u} [Fintype V] [DecidableEq V] {G : MyGraph V} [DecidableRel G.adj]

theorem colorable_of_degree_le (D : ℕ) (hdeg : ∀ v, G.degree v ≤ D) (S : Finset V) :
    ∃ c : V → Fin (D + 1), G.ProperOn S (D + 1) c := by
  induction S using Finset.induction_on with
  | empty =>
    exact ⟨fun _ => 0, by simp [ProperOn]⟩
  | @insert a s ha ih =>
    obtain ⟨c, hc⟩ := ih
    have hErase : (insert a s).erase a = s := Finset.erase_insert ha
    apply extend_proper D (insert a s) a (Finset.mem_insert_self a s) hdeg c
    rw [hErase]
    exact hc

end Berkeley.MyGraph
