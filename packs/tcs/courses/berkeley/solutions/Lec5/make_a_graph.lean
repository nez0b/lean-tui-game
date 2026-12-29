-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Voyage.Berkeley.Graph

/- # Make a graph

  A graph here is a relation packed together with two proofs about it:

      structure MyGraph (V : Type u) where
        adj      : V → V → Prop
        symm     : Symmetric adj          adj x y → adj y x
        loopless : ∀ x, ¬ adj x x

  You cannot build a `MyGraph` without giving the proofs. In return, whoever
  uses one never has to check them again: `G.symm h` flips an edge `h`.

  In the complete graph any two different vertices are joined.

      ●───●
      │ ╳ │        adj x y  :=  x ≠ y
      ●───●

  A colouring is proper on a set S of vertices if no edge inside S has two
  ends of the same colour:

      G.ProperOn S k c  :=  ∀ {x y}, x ∈ S → y ∈ S → G.adj x y → c x ≠ c y

  On the complete graph that forces all colours to be different.
  `Function.Injective c` says: `c x = c y → x = y`.

  TODO: supply the two proofs, then show that claim.
-/

universe u

namespace Berkeley.MyGraph

def completeGraph (V : Type u) : MyGraph V where
  adj x y := x ≠ y
  symm := by
    intro x y h
    exact h.symm
  loopless := by
    intro x h
    exact h rfl

theorem completeGraph_proper {V : Type u} [Fintype V] {k : ℕ} (c : V → Fin k) :
    (completeGraph V).ProperOn Finset.univ k c ↔ Function.Injective c := by
  constructor
  · intro h x y hxy
    by_contra hne
    exact h (Finset.mem_univ x) (Finset.mem_univ y) hne hxy
  · intro h x y _ _ hne hxy
    exact hne (h hxy)

end Berkeley.MyGraph
