-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Lec5.cut_the_loop
import Lec5.walks

/- # Never longer than the map

  If there is a walk from u to v at all, there is one with fewer edges than the
  graph has vertices. A walk with n edges visits n + 1 vertices, so a longer
  one must repeat a vertex, and loops can be cut.

  Cutting may remove many edges at once. So plain induction, from n to n + 1,
  is the wrong tool. Strong induction lets you assume the claim for every
  smaller length:

      ih : ∀ m < n, every walk of length m can be made short

  Two facts are assumed here. The lecture leaves both as homework, and you will
  prove both in Problem Set 3:

      h_pigeon   a list of vertices with no repeats has at most |V| entries
      h_drop     dropping a prefix never makes a walk longer

  From this lecture:
  - `length_toList p : p.toList.length = p.length + 1`
  - `exists_shorter_walk_of_dropTo h_drop p :
       ¬ p.toList.Nodup → ∃ p', p'.length < p.length`

  TODO: the short case, the repeat, and the call to `ih`.
-/

universe u

namespace Berkeley.MyGraph.Walk

variable {V : Type u} [Fintype V] [DecidableEq V] {G : MyGraph V}

theorem exists_short_walk_of_dropTo
    (h_pigeon : ∀ l : List V, l.Nodup → l.length ≤ Fintype.card V)
    (h_drop : ∀ {u v : V} (p : Walk (G := G) u v) (x : V) (hx : x ∈ p.toList),
      (p.dropTo x hx).length ≤ p.length)
    {u v : V} (p_orig : Walk (G := G) u v) :
    ∃ (p : Walk (G := G) u v), p.length < Fintype.card V := by
  have hP : ∀ n, ∀ p : Walk (G := G) u v, p.length = n →
      ∃ p' : Walk (G := G) u v, p'.length < Fintype.card V := by
    intro n
    induction n using Nat.strong_induction_on with
    | _ n ih =>
      intro p hp_len
      by_cases h_small : p.length < Fintype.card V
      · exact ⟨p, h_small⟩
      · have h_dup : ¬ p.toList.Nodup := by
          intro h_nodup
          have h1 := h_pigeon p.toList h_nodup
          rw [length_toList] at h1
          omega
        obtain ⟨q, hq⟩ := exists_shorter_walk_of_dropTo h_drop p h_dup
        exact ih q.length (by omega) q rfl
  exact hP p_orig.length p_orig rfl

end Berkeley.MyGraph.Walk
