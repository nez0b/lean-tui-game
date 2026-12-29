import Voyage.Prelude

/- # The square of a difference

  Every proof in this galaxy opens the same way: expand a squared distance.

      ‖a - b‖²  =  ‖a‖²  -  2⟪a, b⟫  +  ‖b‖²

  In Lean the inner product of `a` and `b` is written `inner ℝ a b`, and `E` is
  any real inner product space. Think of ℝⁿ; nothing here needs a dimension.

  The proof is the one you know. Write `‖v‖²` as `⟪v, v⟫`, open the brackets,
  and use symmetry to merge the two cross terms.

  Useful facts:
  - `real_inner_self_eq_norm_sq v : inner ℝ v v = ‖v‖^2`
  - `inner_sub_left a b c : inner ℝ (a - b) c = inner ℝ a c - inner ℝ b c`
  - `inner_sub_right a b c : inner ℝ a (b - c) = inner ℝ a b - inner ℝ a c`
  - `real_inner_comm a b : inner ℝ b a = inner ℝ a b`

  Mathlib already has this as `norm_sub_sq_real`, and later missions use that
  name. Prove it once by hand first.

  TODO: the first line turns the left side into `inner ℝ (a - b) (a - b)`.
  Open the brackets with `rw`, then close with `ring`.
-/

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem norm_expand (a b : E) :
    ‖a - b‖^2 = ‖a‖^2 - 2 * inner ℝ a b + ‖b‖^2 := by
  rw [← real_inner_self_eq_norm_sq (a - b)]
  rw [inner_sub_left, inner_sub_right, inner_sub_right]
  rw [real_inner_self_eq_norm_sq, real_inner_self_eq_norm_sq, real_inner_comm a b]
  ring
