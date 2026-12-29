# Problem Set 2: a machine and its specification

A machine is a program. A language is a specification. To prove the machine correct is
to prove that two sets of words are equal:

    M.language  =  { w | what we wanted }

You prove it in two directions, or word by word: `w` is in one set exactly when it is in
the other.

```lean
import Voyage.Berkeley.Automata

namespace Berkeley

def acceptsAll : DFA Bit where
  State := Unit
  start := ()
  step := fun _ _ => ()
  accept := fun _ => true

theorem acceptsAll_correct : acceptsAll.language = { _w | True } := by
  ext w
  constructor
  · intro _
    trivial
  · intro _
    rfl
```

`ext w` turns an equality of sets into a statement about one element `w`. Most proofs
about languages begin with it.

## Which end of the list?

`run` reads from the left, so an induction on `a :: w` fits it. But "the last letter is
an I" is about the right end. There are two ways out.

- Split the reading: `run M q (w₁ ++ w₂) = run M (run M q w₁) w₂`. Then handle the last
  letter alone.
- Use the other induction. `List.reverseRecOn` builds a list by adding letters at the
  end.

```lean
example {α : Type} (w : List α) (a : α) : (w ++ [a]).length = w.length + 1 := by
  rw [List.length_append]
  rfl
```

## Make the claim stronger

Suppose you want to show that a machine is right when it begins in its start state. After
one letter it is in some other state, so the induction hypothesis does not fit. The cure
is to prove more: say what the machine does from every state.

```lean
def addTo : Nat → List Nat → Nat
  | acc, [] => acc
  | acc, x :: xs => addTo (acc + x) xs

theorem addTo_eq (xs : List Nat) (acc : Nat) : addTo acc xs = acc + xs.sum := by
  induction xs generalizing acc with
  | nil => simp [addTo]
  | cons x xs ih =>
    rw [addTo, ih, List.sum_cons]
    omega
```

With `acc = 0` alone, this induction would fail. A stronger claim gives a stronger
hypothesis, and that makes the proof easier. The boss needs the same move.
