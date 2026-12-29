# Mirror descent: choose your own distance

Gradient descent measures with `‖x - u‖²`. On a simplex in high dimension that is a
poor ruler. Mirror descent replaces it with the Bregman divergence of a convex
function `ψ`:

    D(y, x)  =  ψ y - ψ x - ψ'(x)(y - x)

and replaces "subtract the gradient" by a small minimization:

    x (t+1)  =  a minimizer over K of   η g_t(w) + D(w, x t)

## No inner product

The space here has a norm and nothing more: `[NormedAddCommGroup E] [NormedSpace ℝ E]`.
So a gradient cannot be a vector. It is a continuous linear map `g : E →L[ℝ] ℝ`.

- `g (x - u)` is the loss difference that used to be `⟪g, x - u⟫`
- `‖g‖` is the operator norm, the largest value of `|g v|` over unit vectors `v`.
  This is the dual norm of the papers.
- `g.le_opNorm v : ‖g v‖ ≤ ‖g‖ * ‖v‖` is Hölder's inequality in this setting

## A worked example: tangent lines do not matter

Adding a linear function to the mirror map changes nothing, because `D` measures the
height above the tangent, and the tangent tilts by the same amount.

```lean
import Voyage.Prelude
import Voyage.Optimization.Mirror

example {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E] (ψ : E → ℝ)
    (l : E →L[ℝ] ℝ) (x y : E) (hd : DifferentiableAt ℝ ψ x) :
    bregman (fun z => ψ z + l z) y x = bregman ψ y x := by
  have h : fderiv ℝ (fun z => ψ z + l z) x = fderiv ℝ ψ x + l :=
    (hd.hasFDerivAt.add l.hasFDerivAt).fderiv
  simp only [bregman, h, ContinuousLinearMap.add_apply, map_sub]
  ring
```

The pattern is the one you will use for the three-point identity. Unfold `bregman`,
split every linear map over sums and differences, and leave the rest to `ring`.

## Old and new, side by side

| Projected gradient descent | Mirror descent |
| --- | --- |
| `‖x - u‖^2 / 2` | `bregman ψ u x` |
| expanding a square | `three_point` |
| the angle at a nearest point | `mirror_optimality` |
| `ogd_step` and `nearest_closer` | `mirror_step` |
| `ogd_regret` | `mirror_linear_regret` |
| `pogd_regret` | `mirror_regret` |

The last two missions show that the left column is the right one with
`ψ = ‖·‖²/2`, and get the old bound back from the new theorem.

## What is assumed

- `ψ` is m-strongly convex on `K` in the norm of the space, with `m > 0`
- `ψ` is differentiable at the points the run visits, but maybe not on all of `K`
- each step is a minimizer. That one exists is a hypothesis here, because it depends
  on `ψ` and `K`. For the squared norm on a closed convex set, `nearest_exists` and
  `gd_is_mirror` together prove it.
