-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 4. MIT.
import Voyage.Berkeley.DecisionTree

/- # Four functions on bits

  An input of n bits is a function from positions to bits:

      abbrev BoolInput (n : ℕ) := Fin n → Bool
      abbrev BoolFn (n : ℕ)    := BoolInput n → Bool

  `Fin n` is the type of numbers below n. The notation `![true, false]` builds
  a function out of `Fin 2`.

  The number of 1s in the input is counted with finite sets:

      def hammingWeight (x : BoolInput n) : ℕ :=
        (Finset.univ.filter (fun i => x i = true)).card
         ^^^^^^^^^^^ ^^^^^^                        ^^^^
         all i       keep those with x i = true    how many

  Four classics depend only on this number:

      OR         at least one 1
      AND        all n bits are 1
      PARITY     an odd number of 1s
      MAJORITY   more than n / 2 ones

  TODO: define them. The checks try your answers on concrete inputs.
-/

open Berkeley (BoolInput hammingWeight)

variable {n : ℕ}

def OR (x : BoolInput n) : Bool :=
  hammingWeight x ≥ 1

def AND (x : BoolInput n) : Bool :=
  hammingWeight x = n

def PARITY (x : BoolInput n) : Bool :=
  hammingWeight x % 2 = 1

def MAJORITY (x : BoolInput n) : Bool :=
  hammingWeight x > n / 2
