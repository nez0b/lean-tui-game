import Regret.run_exists
import Regret.tuned_regret
import Regret.linearize_loss

/- # Boss: projected online gradient descent

  Zinkevich's theorem (2003). The setting:

  - `K` is a convex set in which any two points are at most `D` apart
  - in round `t` the opponent picks a loss `f t`, convex on `K`, differentiable
    at the points of `K`, with gradients of norm at most `G`
  - you play `x t`, then step to a nearest point of `K`:

      x (t+1)  =  nearest point to  x t - η ∇f_t(x t),     η = D / (G √T)

  Then, against every fixed `u` in `K`,

      Σ_{t<T} ( f_t(x t) - f_t(u) )  ≤  D G √T.

  Nobody promised that the losses follow a pattern. They may be chosen by an
  enemy who watches you play.

  You own every piece already:

  - `run_stays h₀ hx t : x t ∈ K`
  - `linearize_loss hf hx hu hd : f x - f u ≤ inner ℝ (∇ f x) (x - u)`
  - `tuned_regret hK hD hG hdiam hg h₀ T hx hu :
       ∑ t ∈ range T, inner ℝ (g t) (x t - u) ≤ D * G * √T`
  - `sum_le_sum : (∀ t ∈ s, a t ≤ b t) → ∑ t ∈ s, a t ≤ ∑ t ∈ s, b t`

  `K` need not be closed here: closedness is what `run_exists` used to show that
  the algorithm can run.

  TODO: assemble them. A `calc` through the linear regret is the clean route.
-/

open Finset
open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem pogd_regret {K : Set E} (hK : Convex ℝ K) {D G : ℝ} (hD : 0 < D) (hG : 0 < G)
    (hdiam : ∀ y ∈ K, ∀ z ∈ K, ‖y - z‖ ≤ D) {f : ℕ → E → ℝ}
    (hf : ∀ t, ConvexOn ℝ K (f t)) (hd : ∀ t, ∀ y ∈ K, DifferentiableAt ℝ (f t) y)
    (hg : ∀ t, ∀ y ∈ K, ‖∇ (f t) y‖ ≤ G) {x : ℕ → E} (h₀ : x 0 ∈ K) (T : ℕ)
    (hx : ∀ t, IsNearest K (x t - (D / (G * √T)) • ∇ (f t) (x t)) (x (t + 1)))
    {u : E} (hu : u ∈ K) :
    ∑ t ∈ range T, (f t (x t) - f t u) ≤ D * G * √T := by
  have hmem := run_stays h₀ hx
  calc ∑ t ∈ range T, (f t (x t) - f t u)
      ≤ ∑ t ∈ range T, inner ℝ (∇ (f t) (x t)) (x t - u) :=
        sum_le_sum fun t _ => linearize_loss (hf t) (hmem t) hu (hd t _ (hmem t))
    _ ≤ D * G * √T :=
        tuned_regret hK hD hG hdiam (fun t => hg t _ (hmem t)) h₀ T hx hu
