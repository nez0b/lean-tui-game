import Voyage.Optimization.Mirror

/- # The three-point identity

  For squared distances, the law of cosines relates three points. The Bregman
  divergence has the same law, for any `ψ`, convex or not:

      (ψ'(x') - ψ'(x)) (u - x')  =  D(u, x) - D(u, x') - D(x', x)

  Read it with `x` the old point, `x'` the new one and `u` the rival. The first
  two terms on the right are "potential before minus potential after", ready to
  telescope. The third is a bonus for having moved.

  The proof is bookkeeping: write out all three divergences, and every value of
  `ψ` cancels.

  Useful facts:
  - `map_sub f a b : f (a - b) = f a - f b`, for a linear map `f`
  - `ContinuousLinearMap.sub_apply f g x : (f - g) x = f x - g x`
  - `simp only [bregman, ...]` rewrites with exactly the listed facts

  TODO: unfold and split with `simp only`, then finish with `ring`.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem three_point (ψ : E → ℝ) (u x x' : E) :
    (fderiv ℝ ψ x' - fderiv ℝ ψ x) (u - x')
      = bregman ψ u x - bregman ψ u x' - bregman ψ x' x := by
  simp only [bregman, map_sub, ContinuousLinearMap.sub_apply]
  ring
