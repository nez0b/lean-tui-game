-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Voyage.Berkeley.Graph

/- # Walks

  A walk from u to v is a list of edges where each starts at the end of the
  one before. Lean can put that rule into the type:

      inductive Walk : V → V → Type
        | nil  : Walk u u
        | cons (h : G.adj u v) (p : Walk v w) : Walk u w

  `Walk u v` is a different type for every pair of ends. A walk that does not
  connect is not wrong, it cannot be written down. To glue `p : Walk u v` and
  `q : Walk v w`, the middle vertices must match, and Lean checks it for you.

      u ──h──▶ v ──────p──────▶ w
      └───────cons h p────────▶ w

      length nil = 0          length (cons h p) = length p + 1
      toList nil = [u]        toList (cons h p) = u :: toList p

  `Walk (G := G) u v` names the graph, since Lean cannot guess it from u and v.

  TODO: gluing adds lengths, and a walk with n edges visits n + 1 vertices.
-/

universe u

namespace Berkeley.MyGraph.Walk

variable {V : Type u} {G : MyGraph V}

theorem length_append {u v w : V}
    (p : Walk (G := G) u v) (q : Walk (G := G) v w) :
    (append p q).length = p.length + q.length := by
  induction p with
  | nil =>
    simp [append, length]
  | cons h p ih =>
    simp [append, length, ih, Nat.succ_add]

theorem length_toList {u v : V} (p : Walk (G := G) u v) :
    p.toList.length = p.length + 1 := by
  induction p with
  | nil =>
    simp [toList, length]
  | cons h p ih =>
    simp [toList, length, ih]

end Berkeley.MyGraph.Walk
