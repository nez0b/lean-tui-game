# Minimax: learning to play

Row picks a mixed strategy `p`, column picks `q`, and row pays `pᵀ A q`. Von
Neumann's theorem says that there is one number `v` which both can guarantee.

    column's best guarantee   ≤   row's best guarantee      easy: weak duality
    column's best guarantee   ≥   row's best guarantee      this planet

The proof plays the game. Row runs projected online gradient descent, column always
best-responds. Small regret for row makes the averages of play almost optimal. A
limit removes the "almost".

## How a game is written

- `ι` and `κ` are finite types: the moves of row and of column
- `A : Matrix ι κ ℝ` is a function, `A i j`
- `stdSimplex ℝ ι` is the set of `p : ι → ℝ` with `0 ≤ p i` and `∑ i, p i = 1`
- `A *ᵥ q` is matrix times vector, `p ⬝ᵥ w` is the dot product, both after
  `open Matrix`
- so the payoff is `p ⬝ᵥ A *ᵥ q`

Here is a small game, solved. Row mixes its two moves equally and pays exactly 1,
whatever column does.

```lean
import Voyage.Optimization.Game
import Mathlib.Tactic
open Matrix

def A : Matrix (Fin 2) (Fin 2) ℝ := !![3, 0; -1, 2]

example (q : Fin 2 → ℝ) (hq : q ∈ stdSimplex ℝ (Fin 2)) :
    ![1 / 2, 1 / 2] ⬝ᵥ A *ᵥ q = 1 := by
  have h : q 0 + q 1 = 1 := by simpa [Fin.sum_univ_two] using hq.2
  simp [A, dotProduct, mulVec, Fin.sum_univ_two]
  linarith
```

`hq.1` says that the entries are nonnegative and `hq.2` that they add up to 1.
`Fin.sum_univ_two` writes a sum over two moves as an addition.

## Two kinds of vectors

`ι → ℝ` carries the max norm and has no inner product. `EuclideanSpace ℝ ι` has the
usual length and inner product, which gradient descent needs. They hold the same
numbers:

    x : EuclideanSpace ℝ ι          x.ofLp : ι → ℝ
    p : ι → ℝ                       WithLp.toLp 2 p : EuclideanSpace ℝ ι

`simplexE ι` is the simplex seen inside `EuclideanSpace`. Only three missions touch
this. Everywhere else strategies are plain functions.

## Compactness, twice

A continuous function on a compact set attains its maximum, so best responses exist.
A sequence in a compact set has a convergent subsequence, so approximate solutions
lead to an exact one. The second fact in Lean:

```lean
import Mathlib.Topology.Sequences
import Mathlib.Topology.MetricSpace.Bounded
import Mathlib.Topology.Instances.Real.Lemmas
open Filter Topology

example (a : ℕ → ℝ) (h : ∀ n, a n ∈ Set.Icc (0 : ℝ) 1) :
    ∃ z ∈ Set.Icc (0 : ℝ) 1, ∃ φ : ℕ → ℕ, StrictMono φ ∧
      Tendsto (a ∘ φ) atTop (𝓝 z) :=
  isCompact_Icc.tendsto_subseq h
```

`φ` picks the subsequence. `Tendsto b atTop (𝓝 z)` is "b n converges to z".

## What is assumed

Each player has at least one move. That is all. The matrix is arbitrary, and no
result is quoted from outside: the regret bound is the one you proved.
