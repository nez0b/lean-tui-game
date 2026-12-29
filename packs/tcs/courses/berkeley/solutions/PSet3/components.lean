-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 3. MIT.
import PSet3.reachable

/- # Connected components

  An equivalence relation cuts a type into classes. Lean makes the classes into
  a type of their own:

      Setoid V       V together with an equivalence relation
      Quotient s     the type of its classes
      Quotient.mk s v   the class of v

  With reachability as the relation, the classes are the connected components.

      ●──●──●     ●──●        five vertices, two components
      a  b  c     d  e        compOf a = compOf b = compOf c ≠ compOf d

  In a quotient, two classes are equal when their members are related:

  - `Quotient.sound : a ≈ b → Quotient.mk s a = Quotient.mk s b`
  - `Quotient.exact : Quotient.mk s a = Quotient.mk s b → a ≈ b`

  Here `a ≈ b` unfolds to `G.Reachable a b`.

  TODO: bundle the three proofs, then go both ways.
-/

universe u

namespace Berkeley.MyGraph

variable {V : Type u} {G : MyGraph V}

theorem reachable_equivalence : Equivalence G.Reachable := by
  exact ⟨reachable_refl, reachable_symm, reachable_trans⟩

def connSetoid (G : MyGraph V) : Setoid V where
  r     := G.Reachable
  iseqv := reachable_equivalence

abbrev Component (G : MyGraph V) : Type u := Quotient G.connSetoid

def compOf (G : MyGraph V) (v : V) : G.Component := Quotient.mk G.connSetoid v

theorem compOf_eq_of_reachable {a b : V} (h : G.Reachable a b) :
    G.compOf a = G.compOf b := by
  exact Quotient.sound h

theorem reachable_of_compOf_eq {a b : V} (h : G.compOf a = G.compOf b) :
    G.Reachable a b := by
  exact Quotient.exact h

end Berkeley.MyGraph
