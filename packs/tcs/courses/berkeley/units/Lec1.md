# Lecture 1: a statement is a type

In Lean, a theorem has a name, a statement and a proof. The statement is a type. The
proof is a value of that type. Lean's checker accepts the pair or it does not, and
nothing else counts.

    theorem  inEq  (a b c : Nat) (h : b < c)  :  a + b < a + c  :=  by ...
             ────  ─────────────  ─────────      ─────────────      ──────
             name  objects        hypothesis     statement          proof

After `by` you write tactics. Each one changes the goal, and you are done when no goal
is left. Put the cursor on a line to see the goal at that point.

## Rewriting and applying

```lean
example (a b c : Nat) (h1 : a = b) (h2 : c = b) : a = c := by
  rw [h1]      -- goal: b = c
  rw [h2]      -- goal: b = b, closed by rfl
```

`rw [h]` with `h : x = y` replaces `x` by `y` in the goal. Write `rw [← h]` to go the
other way.

```lean
example (rain wet : Prop) (h : rain → wet) (hr : rain) : wet := by
  apply h      -- goal: rain
  exact hr
```

`apply` works backwards. It asks: what would be enough? `have` works forwards. It adds
a new fact to what you know.

## Induction

A natural number is 0, or it is `n + 1` for a smaller `n`. So a proof for all numbers
needs two parts.

```lean
def double : Nat → Nat
  | 0 => 0
  | n + 1 => double n + 2

theorem double_eq (n : Nat) : double n = 2 * n := by
  induction n with
  | zero => rfl
  | succ n ih =>
    -- ih : double n = 2 * n
    rw [double, ih]
    omega
```

In the step you get `ih`, the claim for `n`, and you prove the claim for `n + 1`. The
usual moves are: unfold the definition once, rewrite with `ih`, then finish with
arithmetic. The boss of this planet has the same three moves.

## True by definition, or true by proof

`n + 0 = n` holds by `rfl`, because addition is defined by looking at its second
argument. `0 + n = n` is just as true, but the definition is stuck: it does not know
whether `n` is 0. That one needs induction. The difference will follow you through the
whole course. Always ask which argument the definition looks at.
