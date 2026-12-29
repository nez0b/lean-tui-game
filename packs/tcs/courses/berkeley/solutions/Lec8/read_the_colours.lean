-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Lec8.small_enough_to_check
import Lec8.colour_the_graph

/- # From colours to values

  Soundness: someone hands you a colouring `col` of the graph, and you must read
  off an assignment. You may not assume that ground has colour 0, since any
  three colours will do. So call a variable true if its colour is the one after
  the ground colour:

      assign v := decide (col (varNode v) = col groundNode + 1)

  Suppose some clause has all three values equal. Then its three variables have
  the same colour x. The three corners all avoid x, and they all differ. That
  needs four colours, and there are three.

  Useful facts:
  - `hVG v` : variable v and the ground have different colours
  - `hCC c hc i j hij` : corners i and j of clause c have different colours
  - `h0`, `h1`, `h2` : each corner of c differs from its variable
  - `decide_eq_decide : decide p = decide q ↔ (p ↔ q)`
  - `one_colour_left g x y` and `no_room x a b c`, from two missions ago

  TODO: show that equal values mean equal colours, find the contradiction, and
  put the two directions together.
-/

namespace Berkeley

theorem NAEtoColorSoundness {V : Type} (f : NAESat3 V) :
    Is3Colorable (ReductionGraph f) → IsSatisfiable f := by
  intro ⟨⟨col, hcol⟩⟩
  simp only [SimpleGraph.top_adj] at hcol
  have colNe : ∀ {u v : OutputVertex V}, u ≠ v → EdgeRelation f u v → col u ≠ col v :=
    fun hne hedge => hcol ⟨hne, Or.inl hedge⟩
  have hVG : ∀ v : V, col (.varNode v) ≠ col .groundNode := fun v =>
    colNe (by simp) trivial
  have hCC : ∀ c ∈ f, ∀ i j : Fin 3, i ≠ j → col (.clauseNode c i) ≠ col (.clauseNode c j) :=
    fun c hc i j hij => colNe (by simp [hij]) ⟨rfl, hc, hij⟩
  let assign : V → Bool := fun v => decide (col (.varNode v) = col .groundNode + 1)
  have hsame : ∀ u v, assign u = assign v → col (.varNode u) = col (.varNode v) := by
    intro u v h
    have hiff := decide_eq_decide.mp h
    by_cases hu : col (.varNode u) = col .groundNode + 1
    · rw [hu, hiff.mp hu]
    · exact one_colour_left _ _ _ (hVG u) hu (hVG v) (fun hv => hu (hiff.mpr hv))
  refine ⟨assign, ?_⟩
  simp only [SatisfiesNAE3, List.all_eq_true]
  intro c hc
  by_contra hbad
  have hall : assign c.v0 = assign c.v1 ∧ assign c.v0 = assign c.v2 := by
    revert hbad
    simp only [SatisfiesClause]
    cases assign c.v0 <;> cases assign c.v1 <;> cases assign c.v2 <;> simp
  have h0 : col (.clauseNode c 0) ≠ col (.varNode c.v0) := colNe (by simp) (by simp [EdgeRelation])
  have h1 : col (.clauseNode c 1) ≠ col (.varNode c.v1) := colNe (by simp) (by simp [EdgeRelation])
  have h2 : col (.clauseNode c 2) ≠ col (.varNode c.v2) := colNe (by simp) (by simp [EdgeRelation])
  rw [← hsame _ _ hall.1] at h1
  rw [← hsame _ _ hall.2] at h2
  exact no_room _ _ _ _ (hCC c hc 0 1 (by decide)) (hCC c hc 0 2 (by decide))
    (hCC c hc 1 2 (by decide)) h0 h1 h2

theorem NAEtoColorReduction {V : Type} (f : NAESat3 V) :
    IsSatisfiable f ↔ Is3Colorable (ReductionGraph f) := by
  exact ⟨NAEtoColorCompleteness f, NAEtoColorSoundness f⟩

end Berkeley
