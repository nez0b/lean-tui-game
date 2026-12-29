import Descent.mu_le_L
import Descent.contraction

/- # Boss: exponential convergence

  For a μ-strongly convex and L-smooth function, gradient descent with step
  `1/L` satisfies

      f(x T) - f(u)  ≤  (1 - μ/L)^T (f(x 0) - f(u))

  for every `u`; take `u` a minimizer for the usual statement. Optimizers call
  this linear convergence, because the number of correct digits grows linearly
  in `T`. To gain one digit costs about `2.3 L/μ` steps.

  The proof is one induction:

      gap (n+1)  ≤  (1 - μ/L) gap n                      (contraction)
                 ≤  (1 - μ/L) (1 - μ/L)^n gap 0          (induction)

  The second line multiplies the induction hypothesis by `1 - μ/L`, which is only
  legal if that number is not negative. You proved `μ ≤ L` for exactly this. It
  needs two different points in `E`; if there is only one, all points are equal
  and the claim is `0 ≤ 0`. Both cases are prepared below.

  Useful facts:
  - `contraction hμ hLpos hf hd hL x u :
       f (x - (1 / L) • ∇ f x) - f u ≤ (1 - μ / L) * (f x - f u)`
  - `gcongr`, which finds `hc : 0 ≤ 1 - μ / L` and `ih` by itself

  TODO: the induction.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem linear_rate {f : E → ℝ} {μ L : ℝ} (hμ : 0 < μ) (hLpos : 0 < L)
    (hf : StrongConvexOn Set.univ μ f) (hd : Differentiable ℝ f)
    (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖)
    {x : ℕ → E} (hx : ∀ t, x (t + 1) = x t - (1 / L) • ∇ f (x t)) (u : E) (T : ℕ) :
    f (x T) - f u ≤ (1 - μ / L)^T * (f (x 0) - f u) := by
  rcases subsingleton_or_nontrivial E with hE | hE
  · simp [Subsingleton.elim (x T) u, Subsingleton.elim (x 0) u]
  have hc : 0 ≤ 1 - μ / L := sub_nonneg.2 ((div_le_one hLpos).2 (mu_le_L hf hd hL))
  induction T with
  | zero => simp
  | succ n ih =>
    rw [hx n]
    calc f (x n - (1 / L) • ∇ f (x n)) - f u
        ≤ (1 - μ / L) * (f (x n) - f u) := contraction hμ hLpos hf hd hL (x n) u
      _ ≤ (1 - μ / L) * ((1 - μ / L)^n * (f (x 0) - f u)) := by gcongr
      _ = (1 - μ / L)^(n + 1) * (f (x 0) - f u) := by ring
