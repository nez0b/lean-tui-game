# Lecture 3: logic and automata

## There is, for all

| Statement | To prove it | To use `h` |
| --- | --- | --- |
| `∃ x, P x` | `use w`, then prove `P w` | `obtain ⟨w, hw⟩ := h` |
| `∀ x, P x` | `intro x` | `h a`, or `specialize h a` |
| `∃! x, P x` | a witness, `P` for it, and uniqueness | the same three parts |

```lean
import Mathlib.Tactic

example (h : ∃ k : ℕ, 10 = 2 * k) : ∃ m : ℕ, 20 = 4 * m := by
  obtain ⟨k, hk⟩ := h
  use k
  omega
```

To prove an existence claim you must show the object. To use one, you open it and get an
object about which you know nothing but `hk`.

## Yes or no

`by_cases h : P` splits a proof in two: in one half `h : P`, in the other `h : ¬P`.

```lean
example (P Q : Prop) (h1 : P → Q) (h2 : ¬P → Q) : Q := by
  by_cases hp : P
  · exact h1 hp
  · exact h2 hp
```

The lecture says that `P` must be decidable for this. In a proof it need not be. Lean
falls back on the law of excluded middle, which holds for every proposition.
Decidability matters when a program has to branch, in an `if`. There, a machine must be
able to find the answer.

## Machines

A finite automaton is five pieces of data. In Lean that is a structure:

    structure DFA (α : Type) where
      State  : Type                    the set of states
      start  : State                   where it begins
      step   : State → α → State       what one letter does
      accept : State → Bool            which states say yes

`run M q w` reads the word `w` from left to right, starting in state `q`. Here is a
machine that accepts words of length divisible by 3.

```lean
import Voyage.Berkeley.Automata

namespace Berkeley
open Bit

def lengthMod3 : DFA Bit where
  State := Fin 3
  start := 0
  step := fun q _ => q + 1
  accept := fun q => q = 0

#guard accepts lengthMod3 [O, I, I]
#guard !accepts lengthMod3 [O, I]
```

To design a machine, ask what it must remember about the part of the word it has already
read. Each possible memory is a state. This one remembers the length modulo 3.

`#guard` runs a test. It is not a proof about all words. That comes in Problem Set 2.
