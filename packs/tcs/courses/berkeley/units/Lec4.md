# Lecture 4: decision trees and sensitivity

You want to know `f x`, and you pay one coin for each bit of `x` that you look at. How
many coins do you need on the worst input?

| On paper | In Lean |
| --- | --- |
| x ∈ {0,1}ⁿ | `x : BoolInput n`, a function `Fin n → Bool` |
| f : {0,1}ⁿ → {0,1} | `f : BoolFn n` |
| a tree T computes f | `t.computes f`, that is `∀ x, f x = t.eval x` |
| depth of T | `t.depth` |
| D(f) | `DecisionTreeComplexity f` |
| x with bit i flipped | `flipBit x i` |
| s(f, x) and s(f) | `sensitivityAt f x` and `sensitivity f` |

## A tree is data

In `.node i left right` the tree asks for bit `i`, and goes left on 0 and right on 1.

```lean
import Voyage.Berkeley.DecisionTree

namespace Berkeley

def OR2 : DecisionTree 2 :=
  .node 0 (.node 1 (.leaf false) (.leaf true)) (.leaf true)

#guard OR2.depth = 2
#guard pathLength OR2 ![true, false] = 1    -- one look is enough here

example : OR2.computes (fun x => x 0 || x 1) := by decide
```

`decide` works because there are only four inputs. For all `n` at once you need a proof.

## Induction on the tree

```lean
import Voyage.Berkeley.DecisionTree

namespace Berkeley

def leafCount {n : ℕ} : DecisionTree n → ℕ
  | .leaf _ => 1
  | .node _ l r => leafCount l + leafCount r

theorem leafCount_pos {n : ℕ} (t : DecisionTree n) : 0 < leafCount t := by
  induction t with
  | leaf val => simp [leafCount]
  | node i l r ihl ihr =>
    rw [leafCount]
    omega
```

You get a hypothesis for each subtree. If the statement also mentions an input or a
function that changes on the way down, write `induction t generalizing f` so that the
hypotheses hold for every `f`.

## The argument of the lecture

    bit i is sensitive at x     flipping it changes the answer
    the tree never looked at i  then both inputs take the same path
                                and both get the same answer
    so                          every sensitive bit is on the path of x

It follows that s(f, x) ≤ path length ≤ depth, and s(f) ≤ D(f) ≤ n. For AND, on the input
of all ones, every one of these numbers is n.

## What is known beyond this

How far apart can s(f) and D(f) be? For a long time nobody knew whether D(f) is bounded
by a polynomial in s(f). Hao Huang settled the sensitivity conjecture in 2019, and the
answer is yes. The new part of his proof is famously short, and it has been checked in
Lean: see `Archive/Sensitivity.lean` in Mathlib.

A remark on set notation. `{x | x < 5}` means the numbers strictly below 5. The lecture
notes say "at most" there, but 5 is not included.
