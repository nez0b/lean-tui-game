-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3. MIT.
import Voyage.Berkeley.Automata

/- # Build a machine

  A finite automaton reads a word once, left to right, with a fixed amount of
  memory. In Lean it is a structure with four fields:

      structure DFA (α : Type) where
        State  : Type                    what it can remember
        start  : State                   what it knows at first
        step   : State → α → State       how one letter changes that
        accept : State → Bool            does it like where it ended up?

  The alphabet here is `Bit`, with letters `O` and `I`.

  Designing a machine means answering one question: what must I remember about
  the letters so far?

      endsWithI    accept words whose last letter is I
      evenIs       accept words with an even number of I's
      noDoubleI    accept words that never have two I's in a row

  The first two are from the lecture. The third is an extra, and needs three
  states, so it gets a small type of its own.

  TODO: fill in the transitions and the accepting states. The checks run your
  machines on every word of up to six letters.
-/

open Berkeley Bit

def endsWithI : DFA Bit where
  State := Bool          -- was the last letter an I?
  start := false
  step := fun _ b =>
    match b with
    | O => sorry
    | I => sorry
  accept := fun st => sorry

def evenIs : DFA Bit where
  State := Bool          -- false after an even number of I's, true after odd
  start := false
  step := fun st b =>
    match b with
    | O => sorry
    | I => sorry
  accept := fun st => sorry

inductive Mood where
  | calm | alert | ruined

open Mood

def noDoubleI : DFA Bit where
  State := Mood
  start := calm
  step := fun st b =>
    match st, b with
    | calm, O => calm
    | calm, I => sorry
    | alert, O => sorry
    | alert, I => sorry
    | ruined, _ => sorry
  accept := fun st =>
    match st with
    | ruined => false
    | _ => true
