-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 3 and Problem Set 2. MIT.
import Voyage.Berkeley.Automata

/-! Two small machines over `O` and `I`, and the languages they should accept. -/

namespace Berkeley

open Bit

/-- Remembers only whether the last letter was an `I`. -/
def endsWithI : DFA Bit :=
{ State  := Bool
, start  := false
, step   := fun _ b =>
    match b with
    | O => false
    | I => true
, accept := fun st => st
}

/-- The state is `false` after an even number of `I`s, `true` after an odd number. -/
def evenIs : DFA Bit :=
{ State  := Bool
, start  := false
, step   := fun st b =>
    match b with
    | O => st
    | I => !st
, accept := fun st => !st
}

/-- The specification: the last letter is an `I`. -/
def endsWithIWord : List Bit → Prop
  | [] => False
  | [O] => False
  | [I] => True
  | _ :: w' => endsWithIWord w'

def endsWithI_lang : Language Bit :=
  { w | endsWithIWord w }

/-- How many `I`s are in the word? -/
def countI : List Bit → Nat
  | [] => 0
  | O :: w => countI w
  | I :: w => 1 + countI w

def evenI_lang : Language Bit :=
  { w | Even (countI w) }

end Berkeley
