import Voyage.Prelude

/- # One step of online gradient descent

  You stand at `x`. Someone hands you a gradient `g`, and you step to `x - η • g`.
  How much closer to a rival point `u` did that bring you?

  Expand the square, exactly as in school algebra:

      ‖(x - η•g) - u‖²  =  ‖x - u‖²  -  2η⟪g, x - u⟫  +  η²‖g‖²

  Solve for the inner product and you get the identity below. Its left side is
  what this round cost you against `u`. Its right side is "distance before minus
  distance after", plus a small penalty. Every bound in this galaxy grows from
  this one line.

  Useful facts:
  - `norm_sub_sq_real a b : ‖a - b‖^2 = ‖a‖^2 - 2 * inner ℝ a b + ‖b‖^2`
  - `inner_smul_right a b r : inner ℝ a (r • b) = r * inner ℝ a b`
  - `real_inner_comm a b : inner ℝ b a = inner ℝ a b`
  - `norm_smul r a : ‖r • a‖ = ‖r‖ * ‖a‖`

  TODO: `h` regroups the vector for you. Rewrite with it, expand the square,
  and let `field_simp` and `ring` do the arithmetic.
-/

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem ogd_step (x u g : E) (η : ℝ) (hη : 0 < η) :
    inner ℝ g (x - u)
      = (‖x - u‖^2 - ‖(x - η • g) - u‖^2) / (2 * η) + η / 2 * ‖g‖^2 := by
  have h : (x - η • g) - u = (x - u) - η • g := by abel
  rw [h, norm_sub_sq_real (x - u) (η • g), inner_smul_right, norm_smul,
    Real.norm_eq_abs, mul_pow, sq_abs, real_inner_comm g (x - u)]
  field_simp
  ring
