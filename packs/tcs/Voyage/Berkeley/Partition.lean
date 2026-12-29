-- Adapted from CS 294-268 (UC Berkeley, Spring 2026), Lecture 8. MIT.
import Mathlib.Tactic
import Mathlib.Data.Fintype.Sum
import Mathlib.Algebra.BigOperators.Group.Finset.Basic
import Mathlib.Algebra.Order.BigOperators.Group.Finset

/-! Subset Sum and Partition: the definitions for the first half of Lecture 8. -/

namespace Berkeley

variable {U : Type*} [Fintype U] [DecidableEq U]

/-- Can some of the items reach the target `T` exactly? -/
def SubsetSum (w : U → ℕ) (T : ℕ) : Prop :=
  ∃ S : Finset U, (∑ a ∈ S, w a) = T

/-- Can the items be split into two groups of equal weight? -/
def Partition (v : U → ℕ) : Prop :=
  ∃ S : Finset U, (∑ b ∈ S, v b) = (∑ b ∈ Sᶜ, v b)

/-- The old items, and two new ones: `Sum.inr true` and `Sum.inr false`. -/
def partitionWeight (w : U → ℕ) (T : ℕ) : U ⊕ Bool → ℕ
  | Sum.inl a => w a
  | Sum.inr true => 2 * (∑ a, w a) - T
  | Sum.inr false => (∑ a, w a) + T

end Berkeley
