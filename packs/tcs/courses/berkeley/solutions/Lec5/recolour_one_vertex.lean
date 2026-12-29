-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 5. MIT.
import Lec5.a_free_colour

/- # Colour one more vertex

  Suppose everything in S except v is properly coloured. Give v a colour that
  none of its neighbours has, and keep all the others:

      Function.update c v new_col      new_col at v, c everywhere else

  Is this proper on all of S? Take an edge x ~ y and ask which end is v:

                     y = v                      y ≠ v
      x = v     a loop, impossible       new_col against c y: safe
      x ≠ v     c x against new_col      both old colours: use hc

  Useful facts:
  - `h_safe : ∀ w ∈ G.neighbors v, new_col ≠ c w`
  - `G.loopless x : ¬ G.adj x x`      `G.symm h` flips the edge h
  - `simp [neighbors, h]` proves `w ∈ G.neighbors v` from `h : G.adj v w`
  - `False.elim`, or `h.elim`, proves anything from `h : False`

  TODO: the updates are already simplified. Settle the four cases.
-/

universe u

namespace Berkeley.MyGraph

variable {V : Type u} [Fintype V] [DecidableEq V] {G : MyGraph V} [DecidableRel G.adj]

theorem extend_proper (D : ℕ) (S : Finset V) (v : V) (hv : v ∈ S)
    (hdeg : ∀ w, G.degree w ≤ D)
    (c : V → Fin (D + 1)) (hc : G.ProperOn (S.erase v) (D + 1) c) :
    ∃ c' : V → Fin (D + 1), G.ProperOn S (D + 1) c' := by
  obtain ⟨new_col, h_safe⟩ := exists_color_not_in_neighbors D v c (hdeg v)
  refine ⟨Function.update c v new_col, ?_⟩
  intro x y hxS hyS hxy
  by_cases hx : x = v
  · subst hx
    rw [Function.update_self]
    by_cases hy : y = x
    · subst hy
      exact (G.loopless y hxy).elim
    · rw [Function.update_of_ne hy]
      apply h_safe
      simp [neighbors, hxy]
  · rw [Function.update_of_ne hx]
    by_cases hy : y = v
    · subst hy
      rw [Function.update_self]
      apply Ne.symm
      apply h_safe
      simp [neighbors, G.symm hxy]
    · rw [Function.update_of_ne hy]
      apply hc
      · simp [hx, hxS]
      · simp [hy, hyS]
      · exact hxy

end Berkeley.MyGraph
