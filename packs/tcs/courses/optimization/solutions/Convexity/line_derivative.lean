import Voyage.Prelude
import Mathlib.Analysis.Calculus.Gradient.Basic
import Mathlib.Analysis.Calculus.Deriv.Comp

/- # Restrict to a line

  Most facts about functions of many variables are facts about one variable in
  disguise. Fix a point `x` and a direction `d`, and look only along the line:

      φ(s)  =  f (x + s•d),      φ'(t)  =  the derivative of f at x + t•d,
                                           applied to d

  Lean's derivative of `f` at a point `z` is `fderiv ℝ f z`, a linear map: feed
  it a direction and you get the directional derivative, a number. In ℝⁿ that
  number is `⟪∇f z, d⟫`; the gradient is the vector that represents this map.
  You will meet it in the next mission.

  `HasDerivAt φ m t` says: the one-variable function `φ` has slope `m` at `t`.

  Useful facts:
  - `hasDerivAt_id t : HasDerivAt id 1 t`
  - `HasDerivAt.smul_const : HasDerivAt c c' t → ∀ d,
       HasDerivAt (fun s => c s • d) (c' • d) t`
  - `HasDerivAt.const_add : ∀ x, HasDerivAt g g' t →
       HasDerivAt (fun s => x + g s) g' t`
  - `HasFDerivAt.comp_hasDerivAt`, the chain rule for "f after a curve"
  - `hf.hasFDerivAt : HasFDerivAt f (fderiv ℝ f (x + t • d)) (x + t • d)`

  TODO: first the slope of the line itself, `h1`. Build it with `smul_const` and
  `const_add`; `simpa using` clears the leftover `1 • d`. Then the chain rule.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem line_derivative {f : E → ℝ} {x d : E} {t : ℝ}
    (hf : DifferentiableAt ℝ f (x + t • d)) :
    HasDerivAt (fun s : ℝ => f (x + s • d)) (fderiv ℝ f (x + t • d) d) t := by
  have h1 : HasDerivAt (fun s : ℝ => x + s • d) d t := by
    simpa using ((hasDerivAt_id t).smul_const d).const_add x
  exact hf.hasFDerivAt.comp_hasDerivAt t h1
