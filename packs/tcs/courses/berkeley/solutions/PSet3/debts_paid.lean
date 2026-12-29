-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 3. MIT.
import Lec5.short_walk
import PSet3.pigeonhole
import PSet3.dropping_is_shorter

/- # Debts paid

  In Lecture 5 two theorems came with strings attached. They assumed

      h_pigeon   no repeats means at most |V| entries
      h_drop     dropping a prefix never makes a walk longer

  Both are now theorems, with your proofs:

  - `nodup_length_le_card : l.Nodup → l.length ≤ Fintype.card V`
  - `length_dropTo_le p x hx : (p.dropTo x hx).length ≤ p.length`

  A theorem with a hypothesis is a function that is waiting for a proof. Hand
  it the proof, and the hypothesis is gone:

  - `exists_shorter_walk_of_dropTo h_drop p`
  - `exists_short_walk_of_dropTo h_pigeon h_drop p`

  These are the statements exactly as the lecture has them.

  TODO: remove the strings.
-/

universe u

namespace Berkeley.MyGraph.Walk

variable {V : Type u} [DecidableEq V] {G : MyGraph V}

theorem exists_shorter_walk_of_not_nodup {u v : V} (p : Walk (G := G) u v) :
    ¬ p.toList.Nodup → ∃ (p' : Walk (G := G) u v), p'.length < p.length := by
  exact exists_shorter_walk_of_dropTo length_dropTo_le p

theorem exists_short_walk [Fintype V] {u v : V} (p_orig : Walk (G := G) u v) :
    ∃ (p : Walk (G := G) u v), p.length < Fintype.card V := by
  exact exists_short_walk_of_dropTo (fun _ h => nodup_length_le_card h) length_dropTo_le p_orig

end Berkeley.MyGraph.Walk
