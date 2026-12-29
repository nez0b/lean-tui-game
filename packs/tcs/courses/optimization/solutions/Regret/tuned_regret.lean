import Regret.projected_regret

/- # Tuning the step size

  Suppose any two points of `K` are at most `D` apart, and every gradient has
  norm at most `G`. Then the regret is at most

      D²/(2η)  +  η G² T / 2.

  A big step makes the first term small and the second large. They are equal at
  η = D / (G √T), and there the sum is exactly `D G √T`:

      η    small              η = D/(G√T)             η large
      first term wins         both are D G √T / 2     second term wins

  Regret of order √T means that the average regret per round goes to zero. With
  no assumption on the opponent, that is the whole point of online learning.

  The theorem allows `T = 0`. Then both sides are 0, because Lean sets `√0 = 0`
  and an empty sum is 0.

  Useful facts:
  - `step_size hD hG hT`, the arithmetic above, proved for you
  - `projected_regret hK hη hx hu T`, your last bound
  - `sum_const c : ∑ _ ∈ s, c = s.card • c`, `card_range T : (range T).card = T`
  - `nsmul_eq_mul n a : n • a = n * a`

  TODO: justify the three steps of the `calc`.
-/

open Finset

variable {E : Type*} [NormedAddCommGroup E] [InnerProductSpace ℝ E]

theorem step_size {D G : ℝ} (hD : 0 < D) (hG : 0 < G) {T : ℕ} (hT : 0 < T) :
    D^2 / (2 * (D / (G * √T))) + D / (G * √T) / 2 * (T * G^2) = D * G * √T := by
  have hT' : (0 : ℝ) < T := by exact_mod_cast hT
  have hs : 0 < √(T : ℝ) := Real.sqrt_pos.2 hT'
  have h2 : (T : ℝ) = √T ^ 2 := (Real.sq_sqrt hT'.le).symm
  field_simp
  rw [← h2]
  ring

theorem tuned_regret {K : Set E} (hK : Convex ℝ K) {D G : ℝ} (hD : 0 < D) (hG : 0 < G)
    (hdiam : ∀ y ∈ K, ∀ z ∈ K, ‖y - z‖ ≤ D) {x g : ℕ → E} (hg : ∀ t, ‖g t‖ ≤ G)
    (h₀ : x 0 ∈ K) (T : ℕ)
    (hx : ∀ t, IsNearest K (x t - (D / (G * √T)) • g t) (x (t + 1)))
    {u : E} (hu : u ∈ K) :
    ∑ t ∈ range T, inner ℝ (g t) (x t - u) ≤ D * G * √T := by
  rcases T.eq_zero_or_pos with rfl | hT
  · simp
  have hη : 0 < D / (G * √T) := by positivity
  calc ∑ t ∈ range T, inner ℝ (g t) (x t - u)
      ≤ ‖x 0 - u‖^2 / (2 * (D / (G * √T)))
          + D / (G * √T) / 2 * ∑ t ∈ range T, ‖g t‖^2 := by
        exact projected_regret hK hη hx hu T
    _ ≤ D^2 / (2 * (D / (G * √T))) + D / (G * √T) / 2 * ∑ t ∈ range T, G^2 := by
        gcongr
        · exact hdiam _ h₀ _ hu
        · exact hg _
    _ = D * G * √T := by
        rw [sum_const, card_range, nsmul_eq_mul]
        exact step_size hD hG hT
