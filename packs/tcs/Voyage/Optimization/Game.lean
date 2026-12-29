import Mathlib.Analysis.Convex.StdSimplex
import Mathlib.Analysis.InnerProductSpace.PiL2
import Mathlib.Data.Matrix.Mul
import Mathlib.Tactic

/-! Mixed strategies for matrix games. `stdSimplex ℝ ι` is Mathlib's simplex: the
functions `p : ι → ℝ` with `0 ≤ p i` and `∑ i, p i = 1`. -/

/-- The simplex as a set of Euclidean vectors, so that inner products and
projections make sense. `x.ofLp` is the plain function `ι → ℝ` behind `x`. -/
def simplexE (ι : Type*) [Fintype ι] : Set (EuclideanSpace ℝ ι) :=
  {x | x.ofLp ∈ stdSimplex ℝ ι}

/-- The average of the first `T` strategies. -/
noncomputable def average {ι : Type*} (T : ℕ) (p : ℕ → ι → ℝ) : ι → ℝ :=
  (1 / T : ℝ) • ∑ t ∈ Finset.range T, p t
