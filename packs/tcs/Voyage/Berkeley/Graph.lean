-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5 and Problem Set 3. MIT.
import Mathlib.Tactic
import Mathlib.Data.Fintype.Card
import Mathlib.Data.Fintype.Pigeonhole

/-! Graphs, colourings and walks: the definitions for Lecture 5 and Problem Set 3. -/

universe u

namespace Berkeley

/-- A simple graph: a symmetric relation with no loops. -/
structure MyGraph (V : Type u) where
  adj : V → V → Prop
  symm : Symmetric adj
  loopless : ∀ x, ¬ adj x x

namespace MyGraph

variable {V : Type u} {G : MyGraph V}

/-- The vertices adjacent to `v`. -/
def neighbors [Fintype V] [DecidableRel G.adj] (v : V) : Finset V := Finset.univ.filter (G.adj v)

/-- The number of neighbours of `v`. -/
def degree [Fintype V] [DecidableRel G.adj] (v : V) : ℕ := (G.neighbors v).card

/-- No edge inside `S` has two ends of the same colour. -/
def ProperOn (S : Finset V) (k : ℕ) (c : V → Fin k) : Prop :=
  ∀ {x y}, x ∈ S → y ∈ S → G.adj x y → c x ≠ c y

/-- `Walk u v` is the type of walks from `u` to `v`. The ends are part of the type. -/
inductive Walk : V → V → Type u
  | nil  {u : V} : Walk u u
  | cons {u v w : V} (h : G.adj u v) (p : Walk v w) : Walk u w

namespace Walk

/-- The number of edges. -/
def length : {u v : V} → Walk (G := G) u v → Nat
  | _, _, nil       => 0
  | _, _, cons _ p  => Nat.succ p.length

/-- Walk `p`, then walk `q`. -/
def append {u v w : V} :
    Walk (G := G) u v → Walk (G := G) v w → Walk (G := G) u w
  | .nil,      q => q
  | .cons h p, q => cons h (append p q)

/-- The vertices visited, in order, both ends included. -/
def toList : {u v : V} → Walk (G := G) u v → List V
  | u, _, nil       => [u]
  | u, _, cons _ p  => u :: p.toList

/-- The part of the walk `p` that starts at the first visit to `x`. -/
def dropTo [DecidableEq V] {u v : V} (p : Walk (G := G) u v) (x : V)
    (hx : x ∈ p.toList) : Walk (G := G) x v :=
  match p with
  | nil =>
    have h : x = u := by simpa [toList] using hx
    cast (by rw [h]) nil
  | cons h_adj p_rest =>
    if h_eq : u = x then
      cast (by rw [h_eq]) (cons h_adj p_rest)
    else
      dropTo p_rest x (by
        simp [toList] at hx
        cases hx with
        | inl h_is_u => subst h_is_u; contradiction
        | inr h_in_rest => exact h_in_rest)

end Walk

/-- There is some walk from `u` to `v`. -/
def Reachable (u v : V) : Prop :=
  Nonempty (Walk (G := G) u v)

end MyGraph
end Berkeley
