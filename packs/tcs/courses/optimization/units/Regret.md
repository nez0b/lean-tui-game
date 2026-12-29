# Regret: expand, sum, cancel

The opponent shows a vector `g t` after you play `x t`. Your regret against `u` is

    Σ_{t<T} ⟪g t, x t - u⟫

The whole planet is one identity, summed:

    ⟪g, x - u⟫  =  ( ‖x - u‖² - ‖(x - η•g) - u‖² ) / 2η  +  (η/2) ‖g‖²

The bracket telescopes, and the last term is the price of moving. A projection
can only shorten the second distance, so it makes the bound better.

## Sums

Three moves cover nearly every sum in this course.

| Move | Lemma |
| --- | --- |
| compare term by term | `sum_le_sum : (∀ t ∈ s, a t ≤ b t) → ∑ t ∈ s, a t ≤ ∑ t ∈ s, b t` |
| split a sum | `sum_add_distrib`, `sum_sub_distrib` |
| pull out a factor | `mul_sum s f c : c * ∑ i ∈ s, f i = ∑ i ∈ s, c * f i` |

A worked example: if every `a t` is at most `c`, the sum is at most `T * c`.

```lean
import Mathlib.Algebra.Order.BigOperators.Group.Finset
import Mathlib.Tactic
open Finset

example (a : ℕ → ℝ) (c : ℝ) (h : ∀ t, a t ≤ c) (T : ℕ) :
    ∑ t ∈ range T, a t ≤ T * c := by
  calc ∑ t ∈ range T, a t
      ≤ ∑ t ∈ range T, c := sum_le_sum fun t _ => h t
    _ = T * c := by rw [sum_const, card_range, nsmul_eq_mul]
```

`fun t _ => h t` is a function of `t` and of the proof that `t ∈ range T`. The
proof is not needed, so it gets the name `_`.

## gcongr

If two sides have the same shape, `gcongr` asks only for the parts that differ. It
proves the side conditions, such as `0 ≤ η / 2`, with `positivity`.

```lean
import Mathlib.Analysis.Normed.Group.Basic
import Mathlib.Tactic

example {E : Type*} [NormedAddCommGroup E] (g : E) (η G : ℝ) (hη : 0 < η)
    (h : ‖g‖ ≤ G) : η / 2 * ‖g‖^2 ≤ η / 2 * G^2 := by
  gcongr
```

Here the only difference is `‖g‖` against `G`, and `h` is in the context, so nothing
is left to do.

## From "there is" to a function

`IsNearest K y p` is this course's own definition: `p ∈ K`, and no point of `K` is
nearer to `y`. A proof of `∀ y, ∃ p, IsNearest K y p` is not yet an algorithm.
`choose` extracts a function from it:

```lean
import Mathlib.Tactic

example (h : ∀ n : ℕ, ∃ m, n < m) : ∃ next : ℕ → ℕ, ∀ n, n < next n := by
  choose next hnext using h
  exact ⟨next, hnext⟩
```

## Constants

The boss states the bound as `D * G * √T`, for step size `D / (G * √T)`:

- `D` bounds the distance between any two points of `K`
- `G` bounds the norm of every gradient at points of `K`
- both must be positive, because the step size divides by `G`, and a step of 0
  learns nothing

The losses are assumed differentiable. For subgradients the proof is the same, with
`∇ f x` replaced by any `g` that satisfies the first-order inequality.
