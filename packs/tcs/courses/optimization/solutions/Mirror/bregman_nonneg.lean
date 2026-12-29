import Voyage.Optimization.Mirror
import Convexity.first_order

/- # The gap above the tangent

  Gradient descent measures progress with `‖x - u‖²`. Mirror descent lets you
  choose the ruler. Pick a convex function `ψ`, the mirror map, and measure from
  `x` to `y` by the height of `ψ` above its tangent at `x`:

      D(y, x)  =  ψ y - ψ x - ψ'(x)(y - x)            the Bregman divergence

  In Lean: `bregman ψ y x = ψ y - ψ x - fderiv ℝ ψ x (y - x)`.

  There is no inner product on this planet, only a norm. So a gradient is not a
  vector. It is what it always was underneath: a linear map `E →L[ℝ] ℝ` that eats
  a direction and returns a slope. Its operator norm is exactly the dual norm
  that mirror descent papers write as `‖g‖_*`.

  Two basic facts: `D(x, x) = 0`, and `D(y, x) ≥ 0` when `ψ` is convex. The second
  is "the tangent lies below" in new clothes. Note that `D` is not symmetric.

  Useful facts:
  - `first_order_fderiv hf hx hy hd : f x + fderiv ℝ f x (y - x) ≤ f y`
  - `unfold bregman` replaces the name by its definition; `simp [bregman]` does so
    and simplifies, knowing `x - x = 0` and that a linear map sends 0 to 0

  TODO: both facts.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem bregman_self (ψ : E → ℝ) (x : E) : bregman ψ x x = 0 := by
  simp [bregman]

theorem bregman_nonneg {ψ : E → ℝ} {K : Set E} (hψ : ConvexOn ℝ K ψ) {x y : E}
    (hx : x ∈ K) (hy : y ∈ K) (hd : DifferentiableAt ℝ ψ x) :
    0 ≤ bregman ψ y x := by
  have h := first_order_fderiv hψ hx hy hd
  unfold bregman
  linarith
