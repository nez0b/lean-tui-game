-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Mathlib.Tactic

/- # There is, for all

                 to prove it                to use it
      ∃ x, P x   ⟨witness, proof⟩           obtain ⟨x, hx⟩ := h
      ∀ x, P x   intro x, then prove P x    h a : P a

  A `∀` is a function: give it an `a`, get a proof about that `a`. An `∃` is a
  box with a value and a proof inside. `obtain` opens the box, and all you
  learn about the value is what the proof says.

  The last claim below, 12 < 10, is false. That is fine: the hypothesis is
  false too, and from a false hypothesis anything follows. Always check that
  your hypotheses can hold at all.

  TODO: prove all three.
-/

theorem four_plus_one : ∃ n : Nat, n + 1 = 5 := by
  exact ⟨4, rfl⟩

theorem open_the_box (P Q : Nat → Prop) (h : ∃ x, P x) (hPQ : ∀ x, P x → Q x) :
    ∃ x, Q x := by
  obtain ⟨x, hx⟩ := h
  exact ⟨x, hPQ x hx⟩

theorem too_good_to_be_true (h : ∀ n, n < 10) : 12 < 10 := by
  specialize h 12
  exact h
