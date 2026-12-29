import Descent.sufficient_decrease

/- # Downhill all the way

  Gradient descent with step `1/L` is the recursion

      hx : ∀ t, x (t + 1) = x t - (1 / L) • ∇ f (x t)

  Each step lowers `f`, so the values never go up again. "Never goes up" is
  `Antitone` in Lean: `s ≤ t` implies `f (x t) ≤ f (x s)`.

  The rate proof needs this for a simple reason. The potential argument will
  bound the *average* of the values, and since they decrease, the last value is
  at most the average.

  Useful facts:
  - `antitone_nat_of_succ_le : (∀ t, a (t + 1) ≤ a t) → Antitone a`
  - `sufficient_decrease hLpos hd hL x :
       f (x - (1 / L) • ∇ f x) ≤ f x - 1 / (2 * L) * ‖∇ f x‖^2`

  TODO: reduce to one step, then use `sufficient_decrease` at `x t`.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem values_decrease {f : E → ℝ} {L : ℝ} (hLpos : 0 < L)
    (hd : Differentiable ℝ f) (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖)
    {x : ℕ → E} (hx : ∀ t, x (t + 1) = x t - (1 / L) • ∇ f (x t)) :
    Antitone fun t => f (x t) := by
  apply antitone_nat_of_succ_le
  intro t
  have h := sufficient_decrease hLpos hd hL (x t)
  rw [← hx t] at h
  have h2 : 0 ≤ 1 / (2 * L) * ‖∇ f (x t)‖^2 := by positivity
  linarith
