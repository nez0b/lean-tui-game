# Problem Set 3: colourings and connectivity

In Lecture 5 you proved the short walk theorem, but two of its steps were hypotheses.
Here you prove them, and then you state the theorem without them.

    nodup_length_le_card    a list without repeats fits into V     (pigeonhole)
    length_dropTo_le        cutting a walk never makes it longer
            │
            └──▶  exists_short_walk    fewer edges than vertices, no hypotheses

## Pigeonhole for lists

`l.Nodup` says that nothing appears twice in the list `l`. A list without repeats has as
many entries as the set of its entries.

```lean
import Mathlib.Data.Fintype.Card

example (l : List (Fin 3)) (h : 3 < l.length) : ¬ l.Nodup := by
  intro hl
  have h1 : l.toFinset.card = l.length := List.toFinset_card_of_nodup hl
  have h2 : l.toFinset.card ≤ Fintype.card (Fin 3) := Finset.card_le_univ _
  rw [Fintype.card_fin] at h2
  omega
```

## From data to a statement

A walk is data: you can measure it and cut it. "There is a walk" is a statement. In Lean
the step from one to the other is `Nonempty`.

    Walk u v              the type of all walks from u to v
    G.Reachable u v       Nonempty (Walk u v)

To prove it, wrap a walk: `⟨p⟩`. To use it, unwrap: `obtain ⟨p⟩ := h`.

```lean
import Voyage.Berkeley.Graph

namespace Berkeley.MyGraph

example {V : Type} {G : MyGraph V} {a b : V} (h : G.adj a b) : G.Reachable a b :=
  ⟨.cons h .nil⟩
```

## Components

"Reachable" is reflexive, symmetric and transitive. So it cuts the graph into classes,
and each class is a connected component. In Lean you package the relation as a `Setoid`
and take the `Quotient`. Two lemmas move between the two views:

    Quotient.sound : a ≈ b → ⟦a⟧ = ⟦b⟧
    Quotient.exact : ⟦a⟧ = ⟦b⟧ → a ≈ b

```lean
example {V : Type} (s : Setoid V) (a b : V) (h : s.r a b) :
    Quotient.mk s a = Quotient.mk s b :=
  Quotient.sound h
```

## Casts

`dropTo` contains a `cast`, because Lean must be told that `x` and `u` are the same vertex
before it lets the types match. When you meet a cast, look for the equation that caused it
and use `subst` or `cases` on it. Once both sides have the same name, the cast disappears
by `rfl`.
