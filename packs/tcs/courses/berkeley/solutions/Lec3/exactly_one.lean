-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Voyage.Berkeley.Automata

/- # Exactly one

  `∃! x, P x` says "there is exactly one x with P x". Lean unfolds it to

      ∃ x,  P x  ∧  ∀ y, P y → y = x
            it works    nothing else does

  so a proof has three parts: `⟨witness, it works, uniqueness⟩`. Writing `?_`
  for a part leaves it as a goal for later:

      refine ⟨0, rfl, ?_⟩

  A deterministic automaton gives an example. From a state `q`, reading a word
  `w` leads to exactly one state, because `run` is a function:

      def run (M : DFA α) : M.State → List α → M.State
        | q, []     => q
        | q, a :: w => run M (M.step q a) w

  TODO: prove both. They have the same shape.
-/

open Berkeley

theorem only_zero : ∃! n : Nat, n = 0 := by
  refine ⟨0, rfl, ?_⟩
  intro y hy
  exact hy

theorem run_deterministic {α : Type} (M : DFA α) (q : M.State) (w : List α) :
    ∃! q' : M.State, q' = run M q w := by
  refine ⟨run M q w, rfl, ?_⟩
  intro q' hq'
  exact hq'
