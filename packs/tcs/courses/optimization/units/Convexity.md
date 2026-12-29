# Convexity: two bounds on one graph

Everything later in this course uses two facts about a function `f` near a
point `x`:

    first order    f x + ⟪∇f x, y - x⟫  ≤  f y                       (convex)
    smooth         f y  ≤  f x + ⟪∇f x, y - x⟫ + (L/2) ‖y - x‖²      (gradient L-Lipschitz)

A tangent below, a parabola above. This planet proves both from the definitions.

## How the mathematics is written

| You write | Lean writes |
| --- | --- |
| a Hilbert space E | `[NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]` |
| ⟨a, b⟩ | `inner ℝ a b` |
| ∇f(x) | `∇ f x`, after `open scoped Gradient` |
| Σ over t < T | `∑ t ∈ range T, a t`, after `open Finset` |
| f is convex on s | `ConvexOn ℝ s f` |
| f is μ-strongly convex on s | `StrongConvexOn s μ f` |
| the gradient is L-Lipschitz | `∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖` |

`ConvexOn ℝ s f` is a pair. `hf.1` says that `s` is convex. `hf.2` is the
inequality, and it takes its arguments in this order: two memberships, two
nonnegative weights, and the proof that the weights add up to 1.

```lean
import Mathlib.Analysis.Convex.Function
import Mathlib.Tactic

example {E : Type*} [AddCommGroup E] [Module ℝ E] {s : Set E} {f : E → ℝ}
    (hf : ConvexOn ℝ s f) {x y : E} (hx : x ∈ s) (hy : y ∈ s) :
    f ((1 / 2 : ℝ) • x + (1 / 2 : ℝ) • y) ≤ (f x + f y) / 2 := by
  have h := hf.2 hx hy (by norm_num : (0 : ℝ) ≤ 1 / 2)
    (by norm_num : (0 : ℝ) ≤ 1 / 2) (by norm_num)
  simp only [smul_eq_mul] at h
  linarith
```

Two things to notice. Scaling a vector is `•`, not `*`. And after `have h := ...`
the last step is plain arithmetic, so `linarith` finishes.

## Squares of norms

Expanding `‖a - b‖^2` is the most common first move in the course.

```lean
import Voyage.Prelude

example {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] (a b : E) :
    ‖a + b‖^2 + ‖a - b‖^2 = 2 * ‖a‖^2 + 2 * ‖b‖^2 := by
  rw [norm_add_sq_real, norm_sub_sq_real]
  ring
```

After the rewrite, `inner ℝ a b` is just a real number that appears twice with
opposite signs. `ring` treats it as an unknown and cancels it.

## Derivatives along a line

To use a derivative in many dimensions, walk along the line `t ↦ x + t • d`. This
turns `f` into a function of one real variable, where Mathlib has everything. In
Lean, `fderiv ℝ f x` is the derivative as a linear map, and `fderiv ℝ f x d` is
the slope in the direction `d`. The gradient is the vector that represents this
map: `inner_gradient_left hd : inner ℝ (∇ f x) d = fderiv ℝ f x d`.

## The planet in one picture

    convex_chord, line_derivative     ──▶  first_order
    line_derivative                   ──▶  strong_lower_bound
    line_derivative, gradient_gap     ──▶  descent_lemma  (boss)
    telescope, jensen_average         ──▶  later planets
    norm_expand                            a warm-up

When a goal looks awful, read only its shape. If both sides are real numbers and
every ugly part appears on both sides, `linarith` or `ring` will do.
