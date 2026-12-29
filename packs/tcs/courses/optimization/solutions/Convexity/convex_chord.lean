import Voyage.Prelude
import Mathlib.Analysis.Convex.Function

/- # Below the chord

  `ConvexOn ℝ s f` is Lean's way to say that `f` is convex on the set `s`. It is
  a pair:

  - `hf.1 : Convex ℝ s`, the set is convex
  - `hf.2 : x ∈ s → y ∈ s → 0 ≤ a → 0 ≤ b → a + b = 1 →
       f (a • x + b • y) ≤ a • f x + b • f y`

  The dot in `a • x` is "number times vector". On plain numbers it is ordinary
  multiplication, and `smul_eq_mul : a • b = a * b` says so.

  Walk from `x` towards `y`. After a fraction `t` of the way you stand at
  `x + t • (y - x)`, and convexity says the function lies below the chord:

      f (x + t•(y - x))  ≤  f x + t (f y - f x)

  This is the same inequality with weights `1 - t` and `t`.

  Useful fact:
  - `sub_nonneg : 0 ≤ a - b ↔ b ≤ a`, so `sub_nonneg.2 h1 : 0 ≤ 1 - t`

  TODO: `e` rewrites the walking point as a weighted average (`module` is `ring`
  for vectors). Apply `hf.2` with weights `1 - t` and `t`, then tidy up.
-/

variable {E : Type*} [NormedAddCommGroup E] [NormedSpace ℝ E]

theorem convex_chord {f : E → ℝ} {s : Set E} (hf : ConvexOn ℝ s f) {x y : E}
    (hx : x ∈ s) (hy : y ∈ s) {t : ℝ} (h0 : 0 ≤ t) (h1 : t ≤ 1) :
    f (x + t • (y - x)) ≤ f x + t * (f y - f x) := by
  have e : x + t • (y - x) = (1 - t) • x + t • y := by module
  have h := hf.2 hx hy (sub_nonneg.2 h1) h0 (by ring)
  rw [e]
  simp only [smul_eq_mul] at h
  linarith
