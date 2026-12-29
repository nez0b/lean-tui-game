import Convexity.first_order

/- # Convex losses become linear

  So far the loss in each round was linear. Real losses are convex functions.
  The first-order condition reduces one to the other. Read

      f u  ≥  f x + ⟪∇f x, u - x⟫

  as a bound on what you lost against `u`:

      f x - f u  ≤  ⟪∇f x, x - u⟫

  The right side is the linear regret of a round in which the opponent showed you
  `g = ∇f x`. So an algorithm that handles linear losses handles convex ones.

  Useful facts:
  - `first_order hf hx hy hd : f x + inner ℝ (∇ f x) (y - x) ≤ f y`
  - `neg_sub a b : -(a - b) = b - a`
  - `inner_neg_right a b : inner ℝ a (-b) = -inner ℝ a b`

  TODO: apply `first_order` at `x` with `y := u`, and flip the difference.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem linearize_loss {f : E → ℝ} {K : Set E} (hf : ConvexOn ℝ K f) {x u : E}
    (hx : x ∈ K) (hu : u ∈ K) (hd : DifferentiableAt ℝ f x) :
    f x - f u ≤ inner ℝ (∇ f x) (x - u) := by
  have h := first_order hf hx hu hd
  rw [← neg_sub x u, inner_neg_right] at h
  linarith
