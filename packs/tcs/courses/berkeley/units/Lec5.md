# Lecture 5: colouring and walks

A graph on `V` is a relation with two properties:

    structure MyGraph (V : Type u) where
      adj : V → V → Prop
      symm : Symmetric adj
      loopless : ∀ x, ¬ adj x x

To build one, you give the relation and prove both properties.

```lean
import Voyage.Berkeley.Graph

namespace Berkeley

/-- The path 0, 1, 2, ..., n - 1. -/
def pathGraph (n : ℕ) : MyGraph (Fin n) where
  adj i j := i.val + 1 = j.val ∨ j.val + 1 = i.val
  symm := by
    intro i j h
    exact h.symm
  loopless := by
    intro i h
    omega
```

## Colours

`G.ProperOn S k c` says that `c` uses `k` colours and that no edge inside `S` has two ends
of the same colour. The set `S` is there for the induction: you colour the graph one
vertex at a time, and `S` is the part that is done.

If every degree is at most D, then D + 1 colours are enough. The next vertex has at most
D neighbours, so they use at most D colours, and one is free. That is the greedy bound.
The notes call it Brooks' theorem, but Brooks' theorem is stronger: D colours are enough
for a connected graph, unless it is complete or an odd cycle.

```lean
import Voyage.Berkeley.Graph

example (s : Finset (Fin 5)) (h : s.card < 5) : ∃ x, x ∉ s := by
  by_contra hall
  push_neg at hall
  have : s = Finset.univ := Finset.eq_univ_iff_forall.2 hall
  rw [this, Finset.card_univ, Fintype.card_fin] at h
  omega
```

This is the counting step in its plainest form: a set with fewer than 5 of 5 colours
misses one.

## Walks carry their ends

    nil         : Walk u u                      stay where you are
    cons h p    : Walk u w                      h : G.adj u v,  p : Walk v w

`Walk u v` is a type, and the end points are part of it. You cannot join two walks that do
not meet, because `append` has type `Walk u v → Walk v w → Walk u w`. An error of that
kind is a type error. The price is that you sometimes have to convince Lean that two end
points are the same.

    a walk that visits x twice:   u ─▶ x ─▶ a ─▶ x ─▶ v
    cut the loop:                 u ─▶ x ─▶ v

`p.dropTo x hx` is the rest of the walk, starting at the first visit to `x`. If a walk is
longer than the number of vertices, it visits something twice, so it can be cut. Repeat
until it cannot. This planet takes two facts about `dropTo` and counting as hypotheses,
and each mission says so. You pay for both in Problem Set 3.
