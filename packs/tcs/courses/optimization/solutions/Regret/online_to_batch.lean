import Convexity.jensen_average
import Regret.run_exists
import Regret.pogd_regret

/- # From regret to optimization

  Let the opponent be lazy and show the same convex `f` every round. A good
  regret bound is then an optimization guarantee. With `y` the average of your
  points,

      f(y) - f(u)  ≤  (1/T) Σ_t ( f(x t) - f(u) )  ≤  D G √T / T  =  D G / √T.

  The first step is Jensen. The second is the boss you just beat. No step size
  schedule, no smoothness: any algorithm with small regret can minimize.

  Useful facts:
  - `jensen_average hf hx hT :
       f ((1 / T) • ∑ t ∈ range T, x t) ≤ (1 / T) * ∑ t ∈ range T, f (x t)`
  - `sum_sub_distrib a b : ∑ t ∈ s, (a t - b t) = ∑ t ∈ s, a t - ∑ t ∈ s, b t`
  - `sum_const`, `card_range`, `nsmul_eq_mul`, which turn a constant sum into
    `T * c`
  - `hc`, the fact that `1 / T * (T * c) = c`

  TODO: prove the reduction for any sequence of points in `K`. Then feed it the
  boss, with `f t := f` in every round.
-/

open Finset
open scoped Gradient

theorem online_to_batch {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]
    {f : E → ℝ} {K : Set E} (hf : ConvexOn ℝ K f) {x : ℕ → E} (hx : ∀ t, x t ∈ K)
    (u : E) {T : ℕ} (hT : 0 < T) :
    f ((1 / T : ℝ) • ∑ t ∈ range T, x t) - f u
      ≤ (1 / T : ℝ) * ∑ t ∈ range T, (f (x t) - f u) := by
  have hc : 1 / (T : ℝ) * (T * f u) = f u := by field_simp
  have h := jensen_average hf hx hT
  rw [sum_sub_distrib, sum_const, card_range, nsmul_eq_mul, mul_sub, hc]
  linarith

theorem pogd_average {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]
    [CompleteSpace E] {K : Set E} (hK : Convex ℝ K) {D G : ℝ} (hD : 0 < D) (hG : 0 < G)
    (hdiam : ∀ y ∈ K, ∀ z ∈ K, ‖y - z‖ ≤ D) {f : E → ℝ} (hf : ConvexOn ℝ K f)
    (hd : ∀ y ∈ K, DifferentiableAt ℝ f y) (hg : ∀ y ∈ K, ‖∇ f y‖ ≤ G)
    {x : ℕ → E} (h₀ : x 0 ∈ K) {T : ℕ} (hT : 0 < T)
    (hx : ∀ t, IsNearest K (x t - (D / (G * √T)) • ∇ f (x t)) (x (t + 1)))
    {u : E} (hu : u ∈ K) :
    f ((1 / T : ℝ) • ∑ t ∈ range T, x t) - f u ≤ D * G / √T := by
  have hmem := run_stays h₀ hx
  have hs : 1 / (T : ℝ) * (D * G * √T) = D * G / √T := by
    have hT' : (0 : ℝ) < T := by exact_mod_cast hT
    have h2 : (T : ℝ) = √T ^ 2 := (Real.sq_sqrt hT'.le).symm
    have h3 : √(T : ℝ) ≠ 0 := (Real.sqrt_pos.2 hT').ne'
    rw [div_mul_eq_mul_div, div_eq_div_iff hT'.ne' h3]
    nth_rw 3 [h2]
    ring
  rw [← hs]
  -- goal: f (the average) - f u ≤ 1 / T * (D * G * √T)
  refine (online_to_batch hf hmem u hT).trans ?_
  gcongr
  exact pogd_regret hK hD hG hdiam (fun _ => hf) (fun _ => hd) (fun _ => hg) h₀ T hx hu
