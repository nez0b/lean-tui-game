-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Lec8.small_enough_to_check

/- # From values to colours

  The graph for a formula f has these vertices and edges:

      groundNode              joined to every variable
      varNode v               joined to its corners in the clauses
      clauseNode c 0, 1, 2    a triangle, for each clause c in f

  `EdgeRelation f a b` says that there is an edge from a to b. For two corners
  it means: same clause, that clause is in f, and the corners differ.

  Completeness: from a satisfying assignment we make a colouring.

      naeColoring assign : ground ↦ 0,  true ↦ 1,  false ↦ 2,
                           corner k of c ↦ clauseNodeColor (values of c) k

  You must show that the ends of every edge get different colours. `match`
  splits by the kind of the two ends. Most pairs have no edge at all.

  Useful facts, from the last mission:
  - `corner_vs_variable a b c` : each corner differs from its variable
  - `corners_differ a b c h i j hij` : corners differ, if `h : ¬(a = b ∧ b = c)`

  TODO: settle the three kinds of edges.
-/

namespace Berkeley

theorem NAEtoColorCompleteness {V : Type} (f : NAESat3 V) :
    IsSatisfiable f → Is3Colorable (ReductionGraph f) := by
  intro ⟨assign, hsat⟩
  refine ⟨⟨naeColoring assign, ?_⟩⟩
  intro u v ⟨_, hedge⟩
  simp only [SimpleGraph.top_adj]
  suffices key : ∀ {a b : OutputVertex V}, EdgeRelation f a b →
      naeColoring assign a ≠ naeColoring assign b by
    rcases hedge with h | h
    · exact key h
    · exact (key h).symm
  intro a b h
  match a, b with
  | .groundNode, .varNode v | .varNode v, .groundNode =>
    simp only [naeColoring]
    cases assign v <;> simp
  | .varNode v, .clauseNode c k =>
    have hlegs := corner_vs_variable (assign c.v0) (assign c.v1) (assign c.v2)
    rcases h with ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩
    · exact hlegs.1.symm
    · exact hlegs.2.1.symm
    · exact hlegs.2.2.symm
  | .clauseNode c k, .varNode v =>
    have hlegs := corner_vs_variable (assign c.v0) (assign c.v1) (assign c.v2)
    rcases h with ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩ | ⟨rfl, rfl⟩
    · exact hlegs.1
    · exact hlegs.2.1
    · exact hlegs.2.2
  | .clauseNode c₁ i, .clauseNode c₂ j =>
    obtain ⟨rfl, hc, hij⟩ := h
    have hNAE : SatisfiesClause assign c₁ = true := List.all_eq_true.mp hsat c₁ hc
    apply corners_differ _ _ _ _ i j hij
    intro ⟨h01, h12⟩
    simp [SatisfiesClause, h01, h12] at hNAE
  | .groundNode, .groundNode | .groundNode, .clauseNode _ _ | .clauseNode _ _, .groundNode
  | .varNode _, .varNode _ => exact h.elim

end Berkeley
