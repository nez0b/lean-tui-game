# Descent: progress and potential

One function `f`, smooth with constant `L`, and the recursion

    x (t+1) = x t - (1/L) • ∇ f (x t)

The descent lemma gives progress: each step lowers `f` by at least
`‖∇f(x t)‖² / 2L`. Two extra assumptions turn progress into a rate.

    f convex            the gap is paid from a budget (L/2)‖x 0 - u‖²     1/T
    f strongly convex   a big gap forces a big gradient                    (1 - μ/L)^T

## A worked example: no convexity at all

Without convexity you cannot reach the minimum, but the gradients still have to
become small. Sum the progress and telescope.

```lean
import Convexity.telescope
import Descent.sufficient_decrease
open Finset
open scoped Gradient

example {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]
    {f : E → ℝ} {L : ℝ} (hLpos : 0 < L) (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖)
    {x : ℕ → E} (hx : ∀ t, x (t + 1) = x t - (1 / L) • ∇ f (x t)) (T : ℕ) :
    ∑ t ∈ range T, 1 / (2 * L) * ‖∇ f (x t)‖^2 ≤ f (x 0) - f (x T) := by
  rw [← telescope (fun t => f (x t))]
  apply sum_le_sum
  intro t _
  have h := sufficient_decrease hLpos hd hL (x t)
  rw [← hx t] at h
  linarith
```

Read the first line backwards. `telescope` turns a sum of differences into two end
points. With `←` it turns the two end points into a sum, so that both sides can be
compared term by term.

## How `hx` is used

The algorithm is a hypothesis, `hx`, not a program. `rw [hx t]` replaces the new
point by its formula. `rw [← hx t] at h` does the opposite: it recognises the formula
inside `h` and calls it `x (t + 1)`. You will need the second one more often.

## Tactics for this planet

| Goal | Try |
| --- | --- |
| follows by adding known inequalities | `linarith` |
| needs a product of two of them | `nlinarith` |
| `0 ≤` or `0 <` something built from positive parts | `positivity` |
| an equation with division | `field_simp`, then `ring` |
| `a * b ≤ a * c` | `gcongr` |

`linarith` does not multiply. If a proof on paper says "multiply by 1/(2L) and add",
first produce the multiplied inequality with `gcongr`, then call `linarith`.

## About the statements

Both rates hold for every comparison point `u`, not only for a minimizer. That is
stronger than the usual statement and saves a hypothesis: nobody has to prove that a
minimizer exists. `L` appears as a real number with `0 < L`, and `μ ≤ L` is proved.
