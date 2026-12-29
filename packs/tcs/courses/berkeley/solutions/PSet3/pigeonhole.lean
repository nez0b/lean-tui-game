-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 3. MIT.
import Voyage.Berkeley.Graph

/- # No room for repeats

  A list without repeats, with entries from a finite type V, has at most |V|
  entries. This is the first fact that Lecture 5 asked you to take on trust.

      l : List V  ── forget the order ──▶  l.toFinset : Finset V

      l.length  =  l.toFinset.card  ≤  Fintype.card V
              no repeats          a set of vertices

  Useful facts:
  - `List.toFinset_card_of_nodup : l.Nodup → l.toFinset.card = l.length`
  - `Finset.card_le_univ s : s.card ≤ Fintype.card V`

  TODO: state the two halves, then combine them.
-/

universe u

namespace Berkeley.MyGraph.Walk

variable {V : Type u} [Fintype V] [DecidableEq V]

theorem nodup_length_le_card {l : List V} (hl : l.Nodup) :
    l.length ≤ Fintype.card V := by
  have hcard : l.toFinset.card ≤ Fintype.card V := by
    exact Finset.card_le_univ l.toFinset
  have hlen : l.length = l.toFinset.card := by
    exact (List.toFinset_card_of_nodup hl).symm
  rw [hlen]
  exact hcard

end Berkeley.MyGraph.Walk
