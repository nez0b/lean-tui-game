-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Voyage.Berkeley.Graph

/- # There is a free colour

  A vertex v with at most D neighbours, and D + 1 colours to choose from. The
  neighbours can block at most D of them, so one is left.

      neighbours of v:   ●red   ●blue   ●red        3 neighbours, D = 3
      colours:           red  blue  green  grey     green is free, so is grey

  This is the pigeonhole principle, in the form "a bigger set has an element
  that a smaller set lacks".

  `(G.neighbors v).image c` is the set of colours that c gives to neighbours
  of v. An image is never bigger than the set it came from.

  Useful facts:
  - `Finset.card_image_le : (s.image f).card ≤ s.card`
  - `Finset.exists_mem_notMem_of_card_lt_card :
       s.card < t.card → ∃ e ∈ t, e ∉ s`
  - `Finset.mem_image : b ∈ s.image f ↔ ∃ a ∈ s, f a = b`

  TODO: bound the forbidden set, pick a colour outside it, and check that no
  neighbour has that colour.
-/

universe u

namespace Berkeley.MyGraph

variable {V : Type u} [Fintype V] {G : MyGraph V} [DecidableRel G.adj]

theorem exists_color_not_in_neighbors (D : ℕ) (v : V) (c : V → Fin (D + 1))
    (hdeg : G.degree v ≤ D) :
    ∃ col : Fin (D + 1), ∀ w ∈ G.neighbors v, col ≠ c w := by
  let forbidden : Finset (Fin (D + 1)) := (G.neighbors v).image c
  have hforb : forbidden.card ≤ D := by
    exact (Finset.card_image_le).trans hdeg
  have hlt : forbidden.card < (Finset.univ : Finset (Fin (D + 1))).card := by
    simpa using Nat.lt_succ_of_le hforb
  obtain ⟨col, _, hcol⟩ := Finset.exists_mem_notMem_of_card_lt_card hlt
  refine ⟨col, ?_⟩
  intro w hw hEq
  apply hcol
  rw [hEq]
  exact Finset.mem_image.2 ⟨w, hw, rfl⟩

end Berkeley.MyGraph
