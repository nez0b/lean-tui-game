# Lecture 2: tactics at work

Each logical connective comes with one way to prove it and one way to use it. This
table is most of the lecture.

| Statement | To prove it | To use `h` |
| --- | --- | --- |
| `A → B` | `intro ha` | `h ha`, or `apply h` |
| `A ∧ B` | `constructor` | `h.1` and `h.2` |
| `A ∨ B` | `left` or `right` | `cases h with ...` |
| `A ↔ B` | `constructor` | `h.mp`, `h.mpr`, `rw [h]` |
| `¬A` | `intro ha`, then reach `False` | `h ha` |

An implication is a function: give it a proof of `A`, and it returns a proof of `B`.
Negation is a special case, since `¬A` is defined as `A → False`.

```lean
example (A B C : Prop) (h : A ∨ B) (hc : C) : (A ∧ C) ∨ (B ∧ C) := by
  cases h with
  | inl ha =>
    left
    exact ⟨ha, hc⟩
  | inr hb =>
    right
    exact ⟨hb, hc⟩
```

Do not choose `left` or `right` too early. Here you only know which one to pick after
you have looked at `h`.

## Three autopilots

| Tactic | Its world | What it cannot do |
| --- | --- | --- |
| `omega` | linear facts about `ℕ` and `ℤ` | multiply two variables |
| `linarith` | linear inequalities in an ordered field | use that numbers are whole |
| `ring` | equalities in a commutative ring | use a hypothesis |

```lean
import Mathlib.Tactic

example (n : ℕ) (h : 2 * n < 7) : n ≤ 3 := by omega

example (x y : ℚ) (h1 : x + y ≤ 4) (h2 : 1 ≤ y) : x ≤ 3 := by linarith

example (a b : ℤ) : (a - b) ^ 2 = a ^ 2 - 2 * a * b + b ^ 2 := by ring
```

The first example needs `omega`. Over the rationals, `2n < 7` only gives `n < 3.5`. The
lecture says that `omega` is for natural numbers. It handles `ℤ` as well.

## Chains with `calc`

```lean
import Mathlib.Tactic

example (a b c : ℕ) (h1 : a ≤ 2 * b) (h2 : b = c + 1) : a ≤ 2 * c + 2 :=
  calc a ≤ 2 * b := h1
    _ = 2 * (c + 1) := by rw [h2]
    _ = 2 * c + 2 := by ring
```

The underscore stands for the right side of the line above. Lean combines the signs, so
a chain of `≤` and `=` proves `≤`, and one `<` along the way makes it `<`.

## Data with branches

A day of the week has seven cases, so `cases d <;> rfl` checks them all. A tree has
infinitely many shapes, so you need `induction`. It gives you one hypothesis for each
subtree. That is all you need for the boss.
