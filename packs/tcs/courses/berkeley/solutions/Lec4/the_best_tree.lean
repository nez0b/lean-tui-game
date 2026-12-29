-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Lec4.sensitivity_vs_depth
import Lec4.ask_everything

/- # The best tree

  We know s(f) ≤ depth of t, for every tree t that computes f. We want

      s(f) ≤ D(f)

  where D(f) is the depth of the best tree. On paper this step is invisible.
  Lean asks a fair question: is there a best tree at all? If no tree computed f,
  the set of depths would be empty, and Lean's convention is `sInf ∅ = 0`. The
  claim would then say s(f) ≤ 0.

  So first show that the set is not empty. The full tree is in it. Then the
  minimum is attained by some tree, and the bound for that tree is the claim.

  Useful facts:
  - `Nat.sInf_mem : s.Nonempty → sInf s ∈ s`
  - `fullTree_computes f`
  - `sensitivityLeDecisionTreeComplexity : t.computes f → sensitivity f ≤ t.depth`

  TODO: show the set is nonempty, take the best tree, and finish.
-/

open Berkeley

variable {n : ℕ}

theorem sensitivityLeDecisionTreeComplexity_V2 (f : BoolFn n) :
    sensitivity f ≤ DecisionTreeComplexity f := by
  have hne : { d | ∃ t : DecisionTree n, t.computes f ∧ t.depth = d }.Nonempty := by
    exact ⟨_, _, fullTree_computes f, rfl⟩
  obtain ⟨t, ht, hdepth⟩ := Nat.sInf_mem hne
  unfold DecisionTreeComplexity
  rw [← hdepth]
  exact sensitivityLeDecisionTreeComplexity ht
