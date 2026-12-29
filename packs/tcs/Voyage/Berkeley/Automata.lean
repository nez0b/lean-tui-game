-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3 and Problem Set 2. MIT.
import Mathlib.Tactic

/-! Finite automata: what a machine is, how it runs, what it accepts. -/

namespace Berkeley

/-- A deterministic finite automaton over the alphabet `α`. -/
structure DFA (α : Type) where
  State  : Type
  start  : State
  step   : State → α → State
  accept : State → Bool

/-- Read a word from left to right, starting in a given state. -/
def run {α : Type} (M : DFA α) : M.State → List α → M.State
  | q, []     => q
  | q, a :: w => run M (M.step q a) w

/-- Does the machine accept the word? -/
def accepts {α : Type} (M : DFA α) (w : List α) : Bool :=
  M.accept (run M M.start w)

/-- A language is a set of words. -/
abbrev Language (α : Type) := Set (List α)

/-- The words that `M` accepts. -/
def DFA.language {α : Type} (M : DFA α) : Language α :=
  { w | accepts M w = true }

/-- A two-letter alphabet: `O` for zero, `I` for one. -/
inductive Bit where
  | O | I
deriving Repr, DecidableEq

end Berkeley
