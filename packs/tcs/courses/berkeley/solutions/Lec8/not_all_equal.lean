-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Voyage.Berkeley.NaeColoring

/- # Not all equal

  A new puzzle. You have variables that are true or false, and clauses of three
  variables each. A clause is happy if its variables do not all agree.

      ⟨0, 1, 2⟩   needs two different values among x0, x1, x2

      SatisfiesClause assign c   one clause, as a Bool
      SatisfiesNAE3 assign f     all clauses of the list f
      IsSatisfiable f  :=  ∃ assign, SatisfiesNAE3 assign f = true

  An assignment for five variables can be written `![true, false, ...]`. If the
  check is a computation, `rfl` runs it: `⟨![...], rfl⟩`.

  This puzzle has a symmetry that ordinary satisfiability lacks. Flip every
  variable, and every clause keeps its answer.

  Useful fact:
  - `funext : (∀ x, f x = g x) → f = g`

  TODO: solve one instance, find a hopeless one, and prove the symmetry.
-/

namespace Berkeley

def nae_sat_eg : NAESat3 (Fin 5) := [⟨0, 1, 2⟩, ⟨0, 1, 3⟩, ⟨0, 2, 4⟩]

theorem nae_sat_eg_satisfiable : IsSatisfiable nae_sat_eg := by
  exact ⟨![true, false, false, false, false], rfl⟩

theorem one_variable_three_times {V : Type} (v : V) : ¬ IsSatisfiable [⟨v, v, v⟩] := by
  intro ⟨assign, h⟩
  simp [SatisfiesNAE3, SatisfiesClause] at h

theorem flip_clause {V : Type} (assign : V → Bool) (c : NAEclause V) :
    SatisfiesClause (fun v => !assign v) c = SatisfiesClause assign c := by
  simp [SatisfiesClause]

theorem flip_all {V : Type} (assign : V → Bool) (f : NAESat3 V) :
    SatisfiesNAE3 (fun v => !assign v) f = SatisfiesNAE3 assign f := by
  have h : SatisfiesClause (fun v => !assign v) = SatisfiesClause assign :=
    funext (flip_clause assign)
  simp only [SatisfiesNAE3, h]

end Berkeley
