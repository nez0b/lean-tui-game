-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Problem Set 2. MIT.
import Voyage.Berkeley.Automata

/- # Reading in two sittings

  Read the word w₁, stop for tea, then read w₂ from where you stopped. You end
  in the same state as if you had read w₁ ++ w₂ in one go:

           w₁                    w₂
      q ────────▶ run M q w₁ ────────▶ run M q (w₁ ++ w₂)

  `run` is defined by

      run M q []       = q
      run M q (a :: w) = run M (M.step q a) w

  The state changes along the way. So the induction must cover all start
  states: `induction w₁ generalizing q`. Without `generalizing`, `ih` would only
  speak about the original `q`, and you would be stuck after one letter.

  The language of a machine is the set of words it accepts. Being in that set
  is accepting, by definition, so `Iff.rfl` is the whole proof.

  TODO: prove all four.
-/

open Berkeley

theorem run_nil {α : Type} (M : DFA α) (q : M.State) : run M q [] = q := by
  rfl

theorem run_singleton {α : Type} (M : DFA α) (q : M.State) (a : α) :
    run M q [a] = M.step q a := by
  simp [run]

theorem run_append {α : Type} (M : DFA α) (q : M.State) (w₁ w₂ : List α) :
    run M q (w₁ ++ w₂) = run M (run M q w₁) w₂ := by
  induction w₁ generalizing q with
  | nil =>
    simp [run]
  | cons a w₁ ih =>
    simp [run]
    exact ih (M.step q a)

theorem mem_language_iff {α : Type} (M : DFA α) (w : List α) :
    w ∈ M.language ↔ accepts M w = true := by
  exact Iff.rfl
