import Convexity.descent_lemma

/- # Guaranteed progress

  The descent lemma holds for every step size `η`:

      f (x - η∇f x)  ≤  f x - η (1 - Lη/2) ‖∇f x‖²

  The factor `η (1 - Lη/2)` is a parabola in `η`, largest at `η = 1/L`:

      1/2L |          *************              height: η (1 - Lη/2)
           |      *****           *****
           |   ****                   ****
           | ***                         ***
         0 |**                             **
            0              1/L             2/L   η

  With that step, every iteration lowers `f` by at least `‖∇f x‖² / (2L)`.

  Useful fact:
  - `descent_lemma hd hL x η :
       f (x - η • ∇ f x) ≤ f x - η * (1 - L * η / 2) * ‖∇ f x‖^2`

  `rwa [e] at h` rewrites `h` with `e` and then closes the goal with it.

  TODO: the constant is computed in `e`. Specialise the descent lemma.
-/

open scoped Gradient

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E] [CompleteSpace E]

theorem sufficient_decrease {f : E → ℝ} {L : ℝ} (hLpos : 0 < L)
    (hd : Differentiable ℝ f) (hL : ∀ x y, ‖∇ f x - ∇ f y‖ ≤ L * ‖x - y‖) (x : E) :
    f (x - (1 / L) • ∇ f x) ≤ f x - 1 / (2 * L) * ‖∇ f x‖^2 := by
  have e : 1 / L * (1 - L * (1 / L) / 2) = 1 / (2 * L) := by field_simp; norm_num
  have h := descent_lemma hd hL x (1 / L)
  rwa [e] at h
